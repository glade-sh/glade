package storage

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/schema"
)

// CustomMetadataRecordError identifies the rejected occurrence in the input batch.
type CustomMetadataRecordError struct {
	Index int
	Err   error
}

func (e CustomMetadataRecordError) Error() string { return e.Err.Error() }
func (e CustomMetadataRecordError) Unwrap() error { return e.Err }

type UnsupportedMetadataError struct {
	File    string
	Feature string
	Message string
}

func (e UnsupportedMetadataError) Error() string {
	message := e.Message
	if message == "" {
		message = "unsupported metadata"
	}
	if e.Feature != "" {
		message = e.Feature + ": " + message
	}
	if e.File != "" {
		return fmt.Sprintf("metadata %s: %s", e.File, message)
	}
	return "metadata: " + message
}

// ResolveCustomMetadataType resolves a record's type within its explicit
// namespace. A declared package without source has an unknown type inventory.
func ResolveCustomMetadataType(org OrgState, name string, declaredNamespaces []string) (string, bool) {
	namespace := customMetadataObjectNamespace(name)
	if namespace == "" {
		return ResolveObjectName(org, name)
	}
	// A local alias can have the same spelling as the stripped package name.
	// Prefer the full type, including case variants, before resolving aliases.
	if _, ok := org.Objects[name]; ok {
		return name, true
	}
	if full, ok := firstObjectNameFolding(org, objectNameIndexFor(org), name); ok {
		return full, true
	}
	resolved, ok := ResolveObjectName(org, name)
	if ok && strings.EqualFold(NamespaceTokenName(org.Namespace, resolved), name) {
		return resolved, true
	}
	for _, declared := range declaredNamespaces {
		if strings.EqualFold(declared, namespace) {
			return name, true
		}
	}
	return "", false
}

func ApplyCustomMetadataRecords(org *OrgState, records []schema.CustomMetadataRecord, declaredNamespaces ...string) error {
	if org == nil || len(records) == 0 {
		return nil
	}
	// Resolve the batch against a staging view so failures leave the source
	// org untouched and a best-effort retry sees only previously loaded rows.
	staged := org.CloneObjectsShallow(len(records))
	order := make([]int, len(records))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := records[order[i]], records[order[j]]
		if a.ObjectName != b.ObjectName {
			return a.ObjectName < b.ObjectName
		}
		if a.DeveloperName != b.DeveloperName {
			return a.DeveloperName < b.DeveloperName
		}
		return a.File < b.File
	})
	// Resolve against the original schema before prefix allocation can create
	// placeholders. Group case variants of types introduced by this batch too.
	canonicalNames := make(map[string]string)
	ordered := make([]schema.CustomMetadataRecord, len(records))
	for i, index := range order {
		source := records[index]
		view := staged
		if source.OwnerNamespace != nil {
			view = staged.InNamespace(*source.OwnerNamespace)
		}
		name, ok := ResolveCustomMetadataType(view, source.ObjectName, declaredNamespaces)
		if !ok {
			if customMetadataObjectNamespace(source.ObjectName) != "" {
				err := UnsupportedMetadataError{File: source.File, Feature: "custom metadata record", Message: fmt.Sprintf("Custom metadata type %s is not available in this organization.", source.ObjectName)}
				return CustomMetadataRecordError{index, err}
			}
			name = source.ObjectName
		}
		key := strings.ToLower(name)
		if canonical, exists := canonicalNames[key]; exists {
			name = canonical
		} else {
			canonicalNames[key] = name
		}
		source.ObjectName = name
		ordered[i] = source
	}
	ensureCustomMetadataPrefixes(&staged, ordered)
	// Source-backed custom metadata IDs must not overlap the low deterministic
	// IDs used by Apex test helpers such as fflib_IDGenerator. Salesforce's
	// installed metadata records are not allocated from that test sequence.
	generator := NewRuntimeIDGenerator(prefixesForOrg(staged))
	if staged.IDSequences != nil {
		generator.Sequences = copySequences(staged.IDSequences)
	}
	pending := make([]customMetadataPendingRecord, 0, len(ordered))
	affectedObjects := make(map[string]bool)
	for i, source := range ordered {
		objectName := source.ObjectName
		state := staged.Objects[objectName]
		if !affectedObjects[objectName] {
			prepared, err := prepareCustomMetadataState(state, source)
			if err != nil {
				return CustomMetadataRecordError{order[i], err}
			}
			staged.Objects[objectName] = prepared
			EnsureMutableObjectRecords(&staged, objectName)
			state = staged.Objects[objectName]
			affectedObjects[objectName] = true
		}
		id, err := generator.NextUnoccupied(objectName, state.Records)
		if err != nil {
			unsupported := UnsupportedMetadataError{File: source.File, Feature: "custom metadata record", Message: err.Error()}
			return CustomMetadataRecordError{order[i], unsupported}
		}
		fields, refs, err := customMetadataFields(staged, state.Definition, source)
		if err != nil {
			return CustomMetadataRecordError{order[i], err}
		}
		pending = append(pending, customMetadataPendingRecord{
			inputIndex: order[i],
			id:         id,
			objectName: objectName,
			source:     source,
			fields:     fields,
			refs:       refs,
		})
	}
	for _, pendingRecord := range pending {
		state := staged.Objects[pendingRecord.objectName]
		state.PutRecord(pendingRecord.id, Record{
			MetadataSourceUnit: pendingRecord.source.SourceUnit,
			ID:                 pendingRecord.id,
			Object:             pendingRecord.objectName,
			Fields:             cloneValues(pendingRecord.fields),
			System:             SystemFields{SystemModstamp: deterministicSeedSystemTimestamp},
		})
		staged.Objects[pendingRecord.objectName] = state
	}
	for _, pendingRecord := range pending {
		if len(pendingRecord.refs) == 0 {
			continue
		}
		state := staged.Objects[pendingRecord.objectName]
		record := state.Records[pendingRecord.id]
		for field, ref := range pendingRecord.refs {
			id, ok := resolveCustomMetadataRecordID(staged, ref.raw, ref.targets)
			if !ok {
				err := UnsupportedMetadataError{
					File:    pendingRecord.source.File,
					Feature: "custom metadata relationship",
					Message: fmt.Sprintf("cannot resolve %s value %q", field, ref.raw),
				}
				return CustomMetadataRecordError{pendingRecord.inputIndex, err}
			}
			record.Fields[field] = IDValue(id)
		}
		state.PutRecord(pendingRecord.id, record)
		staged.Objects[pendingRecord.objectName] = state
	}
	staged.IDSequences = generator.Sequences
	for objectName := range affectedObjects {
		RebuildObjectIndexes(&staged, objectName)
		state := staged.Objects[objectName]
		state.IndexesShared = false
		staged.Objects[objectName] = state
	}
	staged.ClearRuntimeSchemaStamp()
	*org = staged
	return nil
}

func ensureCustomMetadataPrefixes(org *OrgState, records []schema.CustomMetadataRecord) {
	if org == nil {
		return
	}
	names := make([]string, 0, len(org.Objects)+len(records))
	seen := make(map[string]bool, len(org.Objects)+len(records))
	explicit := make(map[string]string, len(org.Objects))
	for name, state := range org.Objects {
		explicit[name] = state.Definition.KeyPrefix
		if !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	for _, record := range records {
		objectName := record.ObjectName
		if objectName == "" || seen[objectName] {
			continue
		}
		names = append(names, objectName)
		seen[objectName] = true
	}
	prefixes := AssignDeterministicPrefixes(names, explicit)
	for _, name := range names {
		state := org.Objects[name]
		if state.Definition.KeyPrefix == "" && prefixes[name] != "" {
			state.Definition.KeyPrefix = prefixes[name]
			org.Objects[name] = state
		}
	}
}

type customMetadataPendingRecord struct {
	inputIndex int
	id         ID
	objectName string
	source     schema.CustomMetadataRecord
	fields     map[string]Value
	refs       map[string]customMetadataReference
}

type customMetadataReference struct {
	raw     string
	targets []string
}

func prepareCustomMetadataState(state ObjectState, source schema.CustomMetadataRecord) (ObjectState, error) {
	if source.ObjectName == "" {
		return ObjectState{}, UnsupportedMetadataError{File: source.File, Feature: "custom metadata record", Message: "record filename must be Type.Record.md or Type.Record.md-meta.xml"}
	}
	objectName := source.ObjectName
	state.Definition = state.Definition.Clone()
	if state.Definition.APIName == "" {
		state.Definition.APIName = objectName
	}
	if state.Definition.Metadata == nil {
		state.Definition.Metadata = map[string]string{"kind": "customMetadata"}
	} else if !IsCustomMetadataDefinition(state.Definition) {
		return ObjectState{}, UnsupportedMetadataError{File: source.File, Feature: "custom metadata record", Message: objectName + " is not a custom metadata type"}
	}
	if state.Definition.KeyPrefix == "" {
		state.Definition.KeyPrefix = AssignDeterministicPrefixes([]string{objectName}, nil)[objectName]
	}
	if state.Definition.Fields == nil {
		state.Definition.Fields = make(map[string]Field)
	}
	EnsureStandardObjectFields(&state.Definition)
	return state, nil
}

func customMetadataFields(org OrgState, definition ObjectDefinition, source schema.CustomMetadataRecord) (map[string]Value, map[string]customMetadataReference, error) {
	prefix := customMetadataNamespace(org.Namespace, definition.APIName)
	qualifiedName := customMetadataQualifiedName(org.Namespace, definition.APIName, source.DeveloperName)
	// A packaged type's namespace does not determine its records' ownership.
	// Explicit provenance includes unmanaged owners; absent provenance keeps
	// the type-derived fallback used by older metadata artifacts.
	if customMetadataObjectNamespace(definition.APIName) != "" && source.OwnerNamespace != nil {
		prefix = *source.OwnerNamespace
		qualifiedName = source.DeveloperName
		if prefix != "" {
			qualifiedName = prefix + "__" + source.DeveloperName
		}
	}
	namespace := NullValue()
	if prefix != "" {
		namespace = StringValue(prefix)
	}
	fields := map[string]Value{
		"DeveloperName":    StringValue(source.DeveloperName),
		"MasterLabel":      StringValue(labelOrDeveloperName(source.Label, source.DeveloperName)),
		"Label":            StringValue(labelOrDeveloperName(source.Label, source.DeveloperName)),
		"NamespacePrefix":  namespace, // R254: unmanaged metadata has raw null.
		"QualifiedApiName": StringValue(qualifiedName),
		// Native captures read en_US for every record in an en_US org.
		"Language": StringValue("en_US"),
	}
	for fieldName, field := range definition.Fields {
		if field.Type != FieldBoolean {
			if value, ok := DefaultValueForField(field); ok {
				fields[fieldName] = value
			}
			continue
		}
		defaultValue := strings.TrimSpace(field.DefaultValue)
		if defaultValue == "" {
			fields[fieldName] = BooleanValue(false)
			continue
		}
		converted, isRef, err := customMetadataValue(field, defaultValue)
		if err != nil || isRef {
			if err == nil {
				err = fmt.Errorf("expects boolean value, got %q", defaultValue)
			}
			return nil, nil, UnsupportedMetadataError{File: source.File, Feature: "custom metadata field", Message: fmt.Sprintf("%s.%s %v", definition.APIName, fieldName, err)}
		}
		fields[fieldName] = converted
	}
	// A short field in the input belongs to the project supplying the record.
	if source.OwnerNamespace != nil {
		org = org.InNamespace(*source.OwnerNamespace)
	}
	refs := make(map[string]customMetadataReference)
	for _, value := range source.Values {
		fieldName, ok := ResolveFieldName(definition, org.Namespace, value.Field)
		if !ok {
			return nil, nil, UnsupportedMetadataError{File: source.File, Feature: "custom metadata field", Message: fmt.Sprintf("unknown field %s.%s", definition.APIName, value.Field)}
		}
		if value.Nil {
			fields[fieldName] = NullValue()
			continue
		}
		field := definition.Fields[fieldName]
		converted, isRef, err := customMetadataValue(field, value.Value)
		if err != nil {
			return nil, nil, UnsupportedMetadataError{File: source.File, Feature: "custom metadata field", Message: fmt.Sprintf("%s.%s %v", definition.APIName, fieldName, err)}
		}
		if isRef {
			refs[fieldName] = customMetadataReference{
				raw:     value.Value,
				targets: append([]string(nil), field.ReferenceTo...),
			}
			continue
		}
		if fieldReferencesEntityDefinition(field) {
			converted = StringValue(qualifyMetadataRelationshipName(org, definition, field, strings.TrimSpace(value.Value), source))
		}
		fields[fieldName] = converted
	}
	return fields, refs, nil
}

func customMetadataValue(field Field, raw string) (Value, bool, error) {
	raw = strings.TrimSpace(raw)
	switch field.Type {
	case FieldBoolean:
		switch strings.ToLower(raw) {
		case "true":
			return BooleanValue(true), false, nil
		case "false":
			return BooleanValue(false), false, nil
		default:
			return Value{}, false, fmt.Errorf("expects boolean value, got %q", raw)
		}
	case FieldInteger:
		value, err := parseInt64(raw)
		if err != nil {
			return Value{}, false, fmt.Errorf("expects integer value, got %q", raw)
		}
		return IntegerValue(value), false, nil
	case FieldDecimal:
		if raw == "" {
			return NullValue(), false, nil
		}
		return DecimalValue(raw), false, nil
	case FieldDate:
		return DateValue(raw), false, nil
	case FieldDateTime:
		return DateTimeValue(raw), false, nil
	case FieldReference:
		if fieldReferencesEntityDefinition(field) {
			return StringValue(raw), false, nil
		}
		return Value{}, true, nil
	case FieldID:
		return IDValue(ID(raw)), false, nil
	case FieldString, FieldPicklist, FieldMultiPicklist, FieldAny:
		return StringValue(raw), false, nil
	default:
		return Value{}, false, fmt.Errorf("uses unsupported field type %s", field.Type)
	}
}

// qualifyMetadataRelationshipName gives a record's EntityDefinition or
// FieldDefinition reference the namespace a namespaced deploy would add. Source
// names the project's own custom objects and fields without their prefix; the
// org knows them as Namespace__Name. Names that do not resolve to a local
// custom object or field stay as written.
func qualifyMetadataRelationshipName(org OrgState, definition ObjectDefinition, field Field, raw string, source schema.CustomMetadataRecord) string {
	namespace := strings.TrimSpace(org.Namespace)
	if namespace == "" || raw == "" {
		return raw
	}
	qualifyObject := func(name string) string {
		if !isCustomAPIName(name) || hasNamespaceToken(name) {
			return name
		}
		candidate := namespace + "__" + name
		if resolved, ok := ResolveObjectName(org, candidate); ok && strings.EqualFold(resolved, candidate) {
			return resolved
		}
		return name
	}
	targetsField := false
	for _, target := range field.ReferenceTo {
		if strings.EqualFold(target, "FieldDefinition") || strings.EqualFold(target, "EntityParticle") {
			targetsField = true
		}
	}
	if !targetsField {
		return qualifyObject(raw)
	}
	objectName, fieldName, dotted := strings.Cut(raw, ".")
	if !dotted {
		fieldName = raw
		objectName = ""
		if controlling := field.MetadataRelationshipControllingField; controlling != "" {
			if idx := strings.LastIndex(controlling, "."); idx >= 0 {
				controlling = controlling[idx+1:]
			}
			for _, value := range source.Values {
				if MatchesAPIName(namespace, value.Field, controlling) {
					objectName = strings.TrimSpace(value.Value)
				}
			}
		}
	}
	if !isCustomAPIName(fieldName) || hasNamespaceToken(fieldName) || objectName == "" {
		return raw
	}
	qualifiedObject := qualifyObject(objectName)
	resolvedObject, ok := ResolveObjectName(org, qualifiedObject)
	if !ok {
		return raw
	}
	want := namespace + "__" + fieldName
	resolvedField, ok := ResolveFieldName(org.Objects[resolvedObject].Definition, org.Namespace, want)
	if !ok || !strings.EqualFold(resolvedField, want) {
		return raw
	}
	if dotted {
		return qualifiedObject + "." + resolvedField
	}
	return resolvedField
}

func fieldReferencesEntityDefinition(field Field) bool {
	for _, target := range field.ReferenceTo {
		if strings.EqualFold(target, "EntityDefinition") || strings.EqualFold(target, "FieldDefinition") || strings.EqualFold(target, "EntityParticle") {
			return true
		}
	}
	return false
}

func resolveCustomMetadataRecordID(org OrgState, raw string, targets []string) (ID, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	for objectName, state := range org.Objects {
		if !IsCustomMetadataDefinition(state.Definition) {
			continue
		}
		if len(targets) > 0 && !customMetadataObjectMatchesTarget(org, objectName, state.Definition, targets) {
			continue
		}
		for _, record := range state.Records {
			for _, candidate := range customMetadataRecordNames(org.Namespace, state.Definition, record) {
				if strings.EqualFold(candidate, raw) {
					return record.ID, true
				}
			}
		}
	}
	// A raw value that matched no record name may be a literal Id. A developer
	// name can be 15 or 18 letters long, so require the Id to carry the key
	// prefix of a target type.
	if err := ValidateID(ID(raw)); err == nil && customMetadataIDMatchesTarget(org, raw, targets) {
		return ID(raw), true
	}
	return "", false
}

func customMetadataIDMatchesTarget(org OrgState, raw string, targets []string) bool {
	for objectName, state := range org.Objects {
		if !IsCustomMetadataDefinition(state.Definition) || state.Definition.KeyPrefix == "" {
			continue
		}
		if len(targets) > 0 && !customMetadataObjectMatchesTarget(org, objectName, state.Definition, targets) {
			continue
		}
		if strings.HasPrefix(raw, state.Definition.KeyPrefix) {
			return true
		}
	}
	return false
}

func customMetadataObjectMatchesTarget(org OrgState, objectName string, definition ObjectDefinition, targets []string) bool {
	for _, target := range targets {
		target = strings.TrimSpace(target)
		if target == "" {
			continue
		}
		if resolved, ok := ResolveCustomMetadataType(org, target, nil); ok {
			if strings.EqualFold(resolved, objectName) || strings.EqualFold(resolved, definition.APIName) {
				return true
			}
		}
		if customMetadataObjectNamespace(target) != "" {
			continue
		}
		if strings.EqualFold(target, objectName) || strings.EqualFold(target, definition.APIName) {
			return true
		}
		if strings.EqualFold(StripAnyNamespaceToken(target), StripAnyNamespaceToken(objectName)) ||
			strings.EqualFold(StripAnyNamespaceToken(target), StripAnyNamespaceToken(definition.APIName)) {
			return true
		}
	}
	return false
}

func customMetadataRecordNames(namespace string, definition ObjectDefinition, record Record) []string {
	var out []string
	developerName := firstString(record, "DeveloperName")
	qualifiedName := firstString(record, "QualifiedApiName")
	typeName := strings.TrimSuffix(definition.APIName, "__mdt")
	localTypeName := strings.TrimSuffix(StripAnyNamespaceToken(definition.APIName), "__mdt")
	if developerName != "" {
		out = append(out, developerName)
		out = append(out, typeName+"."+developerName)
		if localTypeName != "" && !strings.EqualFold(localTypeName, typeName) {
			out = append(out, localTypeName+"."+developerName)
		}
	}
	if qualifiedName != "" {
		out = append(out, qualifiedName)
		out = append(out, typeName+"."+qualifiedName)
		if localTypeName != "" && !strings.EqualFold(localTypeName, typeName) {
			out = append(out, localTypeName+"."+qualifiedName)
		}
	}
	if namespace != "" && developerName != "" {
		out = append(out, namespace+"__"+developerName)
	}
	return out
}

func labelOrDeveloperName(label, developerName string) string {
	if label != "" {
		return label
	}
	return developerName
}

func customMetadataNamespace(namespace, objectName string) string {
	if objectNamespace := customMetadataObjectNamespace(objectName); objectNamespace != "" {
		return objectNamespace
	}
	if namespace == "" || objectName == "" {
		return ""
	}
	if hasAPISuffix(objectName, "__mdt") && !hasNamespaceToken(objectName) {
		return namespace
	}
	return ""
}

func customMetadataQualifiedName(namespace, objectName, developerName string) string {
	if objectNamespace := customMetadataObjectNamespace(objectName); objectNamespace != "" {
		return objectNamespace + "__" + developerName
	}
	return developerName
}

func customMetadataObjectNamespace(objectName string) string {
	if !hasNamespaceToken(objectName) || !hasAPISuffix(objectName, "__mdt") {
		return ""
	}
	idx := strings.Index(objectName, "__")
	if idx <= 0 {
		return ""
	}
	return objectName[:idx]
}

func firstString(record Record, fields ...string) string {
	for _, field := range fields {
		value, ok := record.GetField(field)
		if ok && value.Kind == ValueString {
			return value.String
		}
	}
	return ""
}

func parseInt64(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}
