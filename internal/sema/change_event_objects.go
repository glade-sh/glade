package sema

import (
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

// During source inference, the semantic merge may already have selected a
// concrete field from an earlier declaration. Keep inferred fields, then apply
// the declared field overlays in runtime order when deriving the event.
func semaChangeEventParents(objects, declared []schema.Object) []schema.Object {
	parents := objects[:len(objects):len(objects)]
	seen := make(map[string]bool)
	for _, object := range declared {
		if !semaHasAPISuffixFold(object.Name, "__c") {
			continue
		}
		key := normalizeName(object.Name)
		if seen[key] {
			parents = append(parents, schema.Object{Name: object.Name, Fields: object.Fields})
		}
		seen[key] = true
	}
	return sobject.MergeSchemaObjects(parents)
}

func semaWithCustomChangeEventObjects(objects, declared []schema.Object) []schema.Object {
	seen := make(map[string]bool, len(objects))
	for _, object := range objects {
		seen[normalizeName(object.Name)] = true
	}
	out := append([]schema.Object(nil), objects...)
	// One event serves every case-equivalent definition of its parent. It
	// mirrors the single parent the runtime builds from those definitions, so
	// field types and inventory completeness match what delivery carries.
	for _, object := range semaChangeEventParents(objects, declared) {
		if !semaHasAPISuffixFold(object.Name, "__c") || object.CustomSettingsType != "" {
			continue
		}
		name := storage.ChangeEventAPIName(object.Name)
		if seen[normalizeName(name)] {
			continue
		}
		var fields []schema.Field
		for _, field := range object.Fields {
			if storage.ChangeEventExcludesBaseField(field.Name) {
				continue
			}
			// Event objects never own a parent's child relationship.
			field.ChildRelationshipName = ""
			field.ChildRelationshipNameInferred = false
			fields = append(fields, field)
		}
		for _, field := range semaCommonSObjectSchemaFields(object) {
			if !storage.ChangeEventExcludesBaseField(field.Name) {
				field.ChildRelationshipName = ""
				fields = semaMergeSchemaField(fields, field)
			}
		}
		fields = semaMergeSchemaField(fields, schema.Field{Name: "ChangeEventHeader", Type: "EventBus.ChangeEventHeader"})
		fields = semaMergeSchemaField(fields, schema.Field{Name: "ReplayId", Type: "Text"})
		out = append(out, schema.Object{Name: name, Fields: fields, Partial: object.Partial})
		seen[normalizeName(name)] = true
	}
	return out
}
