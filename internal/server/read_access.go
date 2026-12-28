package server

import (
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func allowRecord(w http.ResponseWriter, a *vm.DataAccess, object string, record storage.Record, projection []string) bool {
	if a == nil {
		return true
	}
	if !a.Object(object, "isAccessible") || !a.Visible(object, record) {
		writeSalesforceError(w, errUnknownRecord, nativeRESTResourceNotFoundMessage)
		return false
	}
	for _, field := range projection {
		if !a.ReadField(object, field) {
			writeDeniedQuery(w, "SELECT "+strings.Join(projection, ",")+" FROM "+object, object, field)
			return false
		}
	}
	return true
}

func readablePayload(a *vm.DataAccess, name string, payload map[string]any) map[string]any {
	if a != nil {
		for field := range payload {
			if field != "attributes" && field != "Id" && !a.ReadField(name, field) {
				delete(payload, field)
			}
		}
	}
	return payload
}

func readableSchema(a *vm.DataAccess, name string, obj storage.ObjectState) storage.ObjectState {
	if a == nil {
		return obj
	}
	obj.Definition.Relations = slices.DeleteFunc(slices.Clone(obj.Definition.Relations), func(rel storage.Relationship) bool {
		return rel.Field != "" && !a.ReadField(name, rel.Field)
	})
	obj.Definition.Fields = maps.Clone(obj.Definition.Fields)
	for field, def := range obj.Definition.Fields {
		if !a.ReadField(name, field) {
			delete(obj.Definition.Fields, field)
			continue
		}
		if !a.Field(name, field, "isCreateable") {
			def.Createable = storage.BoolFlag(false)
		}
		if !a.Field(name, field, "isUpdateable") {
			def.Updateable = storage.BoolFlag(false)
		}
		if len(def.ReferenceTo) > 0 {
			def.ReferenceTo = slices.DeleteFunc(slices.Clone(def.ReferenceTo), func(target string) bool { return !a.Object(target, "isAccessible") })
		}
		obj.Definition.Fields[field] = def
	}
	return storage.ObjectState{Definition: obj.Definition}
}

func readableRow(a *vm.DataAccess, name string, row storage.Record) storage.Record {
	row.Fields = maps.Clone(row.Fields)
	row.ExplicitNulls = maps.Clone(row.ExplicitNulls)
	for field := range row.Fields {
		if !a.ReadField(name, field) {
			delete(row.Fields, field)
		}
	}
	for field := range row.ExplicitNulls {
		if !a.ReadField(name, field) {
			delete(row.ExplicitNulls, field)
		}
	}
	return row
}

// Enumeration reads the live tables under the server lock.
func (s *Server) readView(r *http.Request) *Server {
	a := s.dataAccess(r)
	if a == nil {
		return s
	}
	return &Server{Org: s.Org, Source: s.Source, access: a}
}

// A detail view contains only requested rows and selected relationship paths.
type detailView struct {
	live   *storage.OrgState
	access *vm.DataAccess
	view   *Server
}

func (s *Server) details(a *vm.DataAccess) detailView {
	org := s.Org.EmptyReadProjection()
	user := s.currentUser(nil, "")
	org.DisplayUser = &user
	v := detailView{s.Org, a, &Server{Org: &org, Source: readSource(s.Source, a), access: a}}
	v.view.detail = &v
	return v
}

func (v detailView) schema(object string) (string, bool) {
	name, ok := storage.ResolveObjectName(*v.live, strings.TrimSpace(object))
	if !ok || !v.access.Object(name, "isAccessible") {
		return "", false
	}
	if _, ok := v.view.Org.Objects[name]; !ok {
		v.view.Org.Objects[name] = readableSchema(v.access, name, v.live.Objects[name])
	}
	return name, true
}

func (v detailView) record(id string) (string, storage.Record, bool) {
	id = strings.TrimSpace(id)
	for name, obj := range v.view.Org.Objects {
		if row, ok := obj.Records[storage.ID(id)]; ok {
			return name, row, true
		}
	}
	name, row, ok := findOrgRecord(v.live, id)
	if !ok {
		return "", storage.Record{}, false
	}
	return v.include(name, row)
}

func (v detailView) include(name string, row storage.Record) (string, storage.Record, bool) {
	if _, ok := v.schema(name); !ok || !v.access.Visible(name, row) {
		return "", storage.Record{}, false
	}
	obj := v.view.Org.Objects[name]
	row = readableRow(v.access, name, row)
	obj.PutRecord(row.ID, row)
	v.view.Org.Objects[name] = obj
	return name, row, true
}

func (v detailView) selectFields(ids, fields, optional []string, layout bool) {
	for _, id := range ids {
		name, row, ok := v.record(id)
		if !ok {
			continue
		}
		if layout {
			for key, field := range v.view.Org.Objects[name].Definition.Fields {
				if field.RelationshipName != "" && field.Type == storage.FieldReference {
					v.parent(row, key)
				}
			}
		}
		for _, refs := range [][]string{fields, optional} {
			for _, ref := range refs {
				target, path, qualified := strings.Cut(ref, ".")
				if !qualified || !strings.EqualFold(name, target) {
					continue
				}
				v.selectParent(name, row, path)
			}
		}
	}
}

func (v detailView) parent(row storage.Record, key string) (string, storage.Record, bool) {
	value, ok := ldsRecordValue(row, key)
	if !ok {
		return "", storage.Record{}, false
	}
	if value.Kind == storage.ValueID {
		return v.record(string(value.ID))
	}
	return v.record(value.String)
}

func (v detailView) selectParent(name string, row storage.Record, path string) {
	relation, rest, nested := strings.Cut(path, ".")
	if !nested {
		return
	}
	for key, field := range v.view.Org.Objects[name].Definition.Fields {
		if field.RelationshipName == relation {
			if parent, record, found := v.parent(row, key); found {
				v.selectParent(parent, record, rest)
			}
			return
		}
	}
}

func readSource(source SourceMetadata, a *vm.DataAccess) SourceMetadata {
	source.ListViews = maps.Clone(source.ListViews)
	source.Compact = maps.Clone(source.Compact)
	source.Layouts = maps.Clone(source.Layouts)
	for name, views := range source.ListViews {
		visible := make([]listViewMetadata, 0, len(views))
		for _, view := range views {
			if slices.ContainsFunc(view.Filters, func(f listViewFilterXML) bool { return !a.ReadField(name, f.Field) }) {
				continue
			}
			view.Columns = slices.DeleteFunc(slices.Clone(view.Columns), func(key string) bool { return !a.ReadField(name, key) })
			view.Preferences = maps.Clone(view.Preferences)
			readablePreferences(a, name, view.Preferences)
			visible = append(visible, view)
		}
		source.ListViews[name] = visible
	}
	for name, layouts := range source.Compact {
		layouts = slices.Clone(layouts)
		for i, l := range layouts {
			layouts[i].Fields = slices.DeleteFunc(slices.Clone(l.Fields), func(key string) bool { return !a.ReadField(name, key) })
		}
		source.Compact[name] = layouts
	}
	for name, layouts := range source.Layouts {
		layouts = slices.Clone(layouts)
		for i, l := range layouts {
			sections := slices.Clone(l.Sections)
			for j, section := range sections {
				cols := slices.Clone(section.Columns)
				for k, col := range cols {
					cols[k].Items = slices.DeleteFunc(slices.Clone(col.Items), func(item layoutItemMetadata) bool { return item.Field != "" && !a.ReadField(name, item.Field) })
				}
				sections[j].Columns = cols
			}
			layouts[i].Sections = sections
		}
		source.Layouts[name] = layouts
	}
	return source
}
