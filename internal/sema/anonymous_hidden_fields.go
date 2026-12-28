package sema

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// WithAnonymousOrgSchema adds the live org's fields and capabilities to an
// anonymous index. Complete source snapshots keep their field inventory.
// When includeStoredRecordType is set, the stored RecordTypeId is authoritative.
func WithAnonymousOrgSchema(index typesys.Index, org *storage.OrgState, includeStoredRecordType bool) typesys.Index {
	if org == nil {
		return index
	}
	if index.Project.Namespace == "" {
		index.Project.Namespace = org.Namespace
	}
	if features := org.ResolvedFeaturesReadOnly(); len(features) != 0 {
		index.OrgShapeFeatures = slices.Concat(index.OrgShapeFeatures, features)
		slices.Sort(index.OrgShapeFeatures)
		index.OrgShapeFeatures = slices.Compact(index.OrgShapeFeatures)
	}
	key := func(name string) string {
		return strings.ToLower(storage.StripNamespaceToken(index.Project.Namespace, name))
	}
	positions := make(map[string]int, len(index.Objects))
	index.Objects = slices.Clone(index.Objects)
	for i, object := range index.Objects {
		positions[key(object.Name)] = i
	}
	for _, name := range slices.Sorted(maps.Keys(org.Objects)) {
		definition := org.Objects[name].Definition
		i, declared := positions[key(name)]
		if declared && index.Objects[i].HasCompleteFieldSnapshot() {
			continue
		}
		object := schemaObjectFromStorageDefinition(definition)
		if declared || (!definition.CompleteFieldSnapshot && storage.IsKnownStandardObject(name)) {
			// The catalog and org feature policy supply standard fields.
			object.Fields = slices.DeleteFunc(object.Fields, func(field schema.Field) bool {
				return !semaIsCustomAPIName(field.Name) && !(includeStoredRecordType && strings.EqualFold(field.Name, "RecordTypeId"))
			})
			if len(object.Fields) == 0 {
				continue
			}
		}
		if declared {
			index.Objects[i].Fields = semaMergeSchemaObjectFields(index.Objects[i].Fields, object.Fields)
			continue
		}
		object.FieldsComplete = definition.CompleteFieldSnapshot
		object.CompleteSnapshot = definition.CompleteFieldSnapshot
		object.CustomSettingsType = definition.Metadata["customSettingsType"]
		positions[key(name)] = len(index.Objects)
		index.Objects = append(index.Objects, object)
	}
	return index
}

// WithoutAnonymousHiddenFields returns index without the object fields that
// anonymous Apex cannot see (vm.AnonymousPolicyHiddenFields), so static SOQL
// and SObject references to them fail to compile as unknown fields. Native
// admin_optional_field_api_matrix anonStatic rows: compileError with no field
// grant, compiled with one. The input index is not modified.
func WithoutAnonymousHiddenFields(index typesys.Index, hidden map[string][]string) typesys.Index {
	if len(hidden) == 0 {
		return index
	}
	prefix := ""
	if index.Project.Namespace != "" {
		prefix = strings.ToLower(index.Project.Namespace) + "__"
	}
	local := func(name string) string {
		name = strings.ToLower(name)
		if prefix != "" {
			name = strings.TrimPrefix(name, prefix)
		}
		return name
	}
	byObject := make(map[string]map[string]bool, len(hidden))
	for object, fields := range hidden {
		set := make(map[string]bool, len(fields))
		for _, field := range fields {
			set[local(field)] = true
		}
		byObject[local(object)] = set
	}
	objects := make([]schema.Object, len(index.Objects))
	copy(objects, index.Objects)
	changed := false
	for i, object := range objects {
		set := byObject[local(object.Name)]
		if len(set) == 0 {
			continue
		}
		fields := make([]schema.Field, 0, len(object.Fields))
		for _, field := range object.Fields {
			if !set[local(field.Name)] {
				fields = append(fields, field)
			}
		}
		if len(fields) != len(object.Fields) {
			objects[i].Fields = fields
			objects[i].FieldsWithheld = len(fields) == 0
			changed = true
		}
	}
	// Mask platform fields even when retrieved metadata also declared them.
	// The standard catalog could otherwise supply the removed declarations.
	seen := make(map[string]bool, len(objects))
	for i, object := range index.Objects {
		key := local(object.Name)
		seen[key] = true
		if withheld := withheldPlatformFields(hidden, key, local); len(withheld) > 0 {
			objects[i].WithheldFields = withheld
			changed = true
		}
	}
	for name := range hidden {
		key := local(name)
		if seen[key] || strings.HasSuffix(key, "__c") {
			continue
		}
		object := schema.Object{Name: name, WithheldFieldsOnly: true}
		if withheld := withheldPlatformFields(hidden, key, local); len(withheld) > 0 {
			object.WithheldFields = withheld
			objects = append(objects, object)
			changed = true
		}
	}
	if !changed {
		return index
	}
	index.Objects = objects
	return index
}

// AnalyzeAnonymousWithFieldVisibility applies the request's field policy to
// schema lookup and preserves visibility information for native diagnostics.
func AnalyzeAnonymousWithFieldVisibility(index typesys.Index, source, apiVersion string, hidden map[string][]string, constructorHidden func(string, string) bool, org *storage.OrgState) (typesys.Index, Result) {
	index = WithoutAnonymousHiddenFields(index, hidden)
	return index, analyzeAnonymous(index, source, apiVersion, false, constructorHidden, hidden, org, nil)
}

func (a *Analyzer) anonymousPolicyFieldHidden(object, field string) bool {
	object = storage.StripNamespaceToken(a.namespace, object)
	field = storage.StripNamespaceToken(a.namespace, field)
	for name, fields := range a.anonymousPolicyHiddenFields {
		if strings.EqualFold(name, object) && slices.ContainsFunc(fields, func(name string) bool {
			return strings.EqualFold(name, field)
		}) {
			return true
		}
	}
	return false
}

// Standard objects can have partial field lists. Removing the declaration
// alone leaves a custom field open to inference.
// NATIVE parent_key_more/org.tsv:110-141,146-177 anonymous 50.0, 62.0, 67.0, 68.0
func withheldPlatformFields(hidden map[string][]string, key string, local func(string) string) []string {
	var out []string
	for name, fields := range hidden {
		if local(name) != key {
			continue
		}
		for _, field := range fields {
			if semaHasLowerSuffix(field, "__c") && !storage.IsKnownStandardObject(name) {
				continue
			}
			out = append(out, field)
		}
	}
	return out
}
