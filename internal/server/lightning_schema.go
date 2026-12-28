package server

import (
	"net/http"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Use the same field and child inventory as REST. Keep the selected records
// and add reverse edges even when the child table has no selected records.
func (v detailView) wireSchema(s *Server, r *http.Request) {
	org := v.view.Org
	org.ReadChildRelations = make(map[string]map[string][]storage.Relationship)
	for name, obj := range org.Objects {
		def, payload := s.objectDescribe(r, "v"+s.accessVersion(r), name)
		if payload == nil {
			storage.DeleteObject(org, name)
			continue
		}
		fields := make(map[string]storage.Field)
		for _, row := range payload["fields"].([]map[string]any) {
			key, _ := row["name"].(string)
			f, ok := def.Fields[key]
			if !ok {
				f, ok = obj.Definition.Fields[key]
			}
			if !ok {
				continue
			}
			if targets, ok := row["referenceTo"].([]string); ok {
				f.ReferenceTo = targets
			}
			fields[key] = f
		}
		def.Fields = fields
		obj.Definition = readableSchema(v.access, name, storage.ObjectState{Definition: def}).Definition
		org.Objects[name] = obj
		children := make(map[string][]storage.Relationship)
		org.ReadChildRelations[name] = children
		for _, row := range payload["childRelationships"].([]map[string]any) {
			child, _ := row["childSObject"].(string)
			field, _ := row["field"].(string)
			rel, _ := row["relationshipName"].(string)
			if child != "" && rel != "" {
				children[child] = append(children[child], storage.Relationship{
					Field: field, ParentObjects: []string{name}, ChildRelationship: rel,
				})
			}
		}
	}
}

// Only the requested page needs record payloads.
func (s *Server) listWireView(r *http.Request, op string, config map[string]any) *Server {
	a := s.dataAccess(r)
	if a == nil {
		return s
	}
	v := s.details(a)
	if strings.HasPrefix(op, "getRelatedList") {
		v.schema(listConfigString(config, "parentObjectApiName"))
		if id := listConfigString(config, "parentRecordId"); id != "" {
			v.record(id)
		}
	} else {
		v.schema(listConfigString(config, "objectApiName"))
		for _, entry := range listStrings(config["names"]) {
			object, _, _ := strings.Cut(entry, ".")
			v.schema(object)
		}
	}
	v.wireSchema(s, r)
	return v.view
}
