package sema

import (
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// Reuse the runtime org-shape field model against an isolated schema view.
// Features come from the immutable index, not the live project filesystem.
func enrichIndexWithOrgShapeFields(index typesys.Index) typesys.Index {
	if len(index.OrgShapeFeatures) == 0 || len(index.OrgShapeFeatures) == 1 && index.OrgShapeFeatures[0] == project.UnspecifiedStandardFieldShape {
		return index
	}
	registry := sobject.BuildDescribeRegistry(schema.Schema{Objects: index.Objects})
	org := storage.NewOrgState()
	org.Namespace = index.Project.Namespace
	for name, describe := range registry.Objects {
		org.Objects[name] = storage.ObjectState{Definition: sobject.ToObjectDefinition(describe)}
	}
	featureObjects := storage.StandardFeatureObjectNames(index.OrgShapeFeatures)
	for _, name := range featureObjects {
		storage.EnsureStandardObjectForReading(&org, name)
	}
	storage.ApplyProjectOrgShape(&org, index.OrgShapeFeatures)
	objects := append([]schema.Object(nil), index.Objects...)
	knownObjects := make(map[string]bool, len(objects))
	for _, object := range objects {
		knownObjects[normalizeName(object.Name)] = true
	}
	for _, name := range featureObjects {
		if !knownObjects[normalizeName(name)] {
			objects = append(objects, schema.Object{Name: name, Partial: true})
		}
	}
	for i, object := range objects {
		state, ok := org.Objects[object.Name]
		if !ok {
			continue
		}
		if len(object.Fields) == 0 && !semaPrivateStandardObjects.Load() && storage.SharedStandardDefinition(&org, object.Name) {
			objects[i].Fields = semaSharedStandardFields(state.Definition)
			continue
		}
		objects[i].Fields = semaAppendStandardFields(object.Fields, state.Definition)
	}
	index.Objects = objects
	return index
}

// semaAppendStandardFields returns a new list: the declared fields, then the
// fields of the definition that are not declared. It preserves original
// declarations and metadata; only the prepared semantic view gets the shared
// synthetic fields.
func semaAppendStandardFields(declared []schema.Field, definition storage.ObjectDefinition) []schema.Field {
	fields := append([]schema.Field(nil), declared...)
	known := make(map[string]bool, len(fields))
	for _, field := range fields {
		known[normalizeName(field.Name)] = true
	}
	for _, field := range semaSchemaFieldsFromStandardDefinition(definition) {
		if !known[normalizeName(field.Name)] {
			fields = append(fields, field)
			known[normalizeName(field.Name)] = true
		}
	}
	return fields
}
