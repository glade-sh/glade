package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

type accessKey struct{}

// Composite reads share a pass until a write or a change of working org.
type requestAccess struct {
	org  *storage.OrgState
	api  string
	pass *vm.DataAccess
}

func (s *Server) hasPermissionFiles() bool {
	p := &s.Source.Project
	return len(p.ProfileFiles)+len(p.PermissionSetFiles)+len(p.PermissionSetGroupFiles)+len(p.MutingPermissionSetFiles)+len(p.PermissionAssignmentFiles) != 0
}

func (s *Server) withRequestAccess(r *http.Request) *http.Request {
	if !s.hasPermissionFiles() {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), accessKey{}, &requestAccess{}))
}

func (s *Server) accessVersion(r *http.Request) string {
	if strings.HasPrefix(r.URL.Path, "/lightning/wire/") {
		return sourceAPIVersion(s.Source.Project.SourceAPIVersion)
	}
	return strings.TrimPrefix(versionFromRequest(r), "v")
}

func (s *Server) dataAccess(r *http.Request) *vm.DataAccess {
	if s == nil || s.Org == nil || !s.hasPermissionFiles() {
		return nil
	}
	slot, _ := r.Context().Value(accessKey{}).(*requestAccess)
	// The administrator bypass is independent of the API version.
	if slot != nil && slot.org == s.Org && slot.pass == nil {
		return nil
	}
	api := s.accessVersion(r)
	if slot != nil && slot.org == s.Org && slot.api == api {
		return slot.pass
	}
	a := s.accessForUser(s.currentUser(r, ""), api)
	if slot != nil {
		*slot = requestAccess{s.Org, api, a}
	}
	return a
}

// unrestrictedUser reports an administrator, and a user of an org that does not
// say which profile the user has.
func (s *Server) unrestrictedUser(user storage.Record) bool {
	id := storage.ID(userString(user, "ProfileId", ""))
	_, profile, ok := storage.LookupRecordByID(s.Org.Objects["Profile"].Records, id)
	name := storage.ProfileName(profile)
	return !ok || profile.System.IsDeleted || name == "" || name == "System Administrator"
}

func (s *Server) accessForUser(user storage.Record, api string) *vm.DataAccess {
	if !s.hasPermissionFiles() {
		return nil
	}
	if s.unrestrictedUser(user) {
		return nil
	}
	if api == "" {
		api = storage.DefaultRESTAPIVersion
	}
	return s.accessIndexes.ForUser(*s.Org, user, api)
}

func (s *Server) authorizeQuery(w http.ResponseWriter, r *http.Request, org *storage.OrgState, query *soql.Query, source string, ctx *soql.ExecutionContext) bool {
	if access := s.dataAccess(r); access != nil {
		if object, field := access.RestrictQuery(org, query, ctx); object != "" {
			writeDeniedQuery(w, source, object, field)
			return false
		}
	}
	return true
}

func writeDeniedQuery(w http.ResponseWriter, source, object, field string) {
	code, token, message := "INVALID_TYPE", object, soql.MissingObjectMessage(object)
	if field != "" {
		code, token, message = "INVALID_FIELD", field, soql.MissingColumnMessage(field, object)
	}
	offset := strings.Index(strings.ToLower(source), strings.ToLower(token))
	if line, column, found := soql.QueryFieldPosition(source, token); found {
		offset = 0
		for i := 1; i < line; i++ {
			offset += strings.IndexByte(source[offset:], '\n') + 1
		}
		offset += column - 1
	}
	if offset >= 0 && offset <= len(source) {
		message = restQueryErrorAt(source, offset, message)
	}
	writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: code, Message: message}})
}

func restrictObjectFlags(a *vm.DataAccess, payload map[string]any, object string) {
	for key, method := range map[string]string{"createable": "isCreateable", "updateable": "isUpdateable", "deletable": "isDeletable"} {
		if enabled, _ := payload[key].(bool); enabled {
			payload[key] = a.Object(object, method)
		}
	}
}

func restrictDescribe(a *vm.DataAccess, payload map[string]any, object string) {
	restrictObjectFlags(a, payload, object)
	fields, _ := payload["fields"].([]map[string]any)
	visible := make([]map[string]any, 0, len(fields))
	for _, row := range fields {
		name, _ := row["name"].(string)
		if !a.ReadField(object, name) {
			continue
		}
		for key, method := range map[string]string{"createable": "isCreateable", "updateable": "isUpdateable"} {
			if enabled, _ := row[key].(bool); enabled {
				row[key] = a.Field(object, name, method)
			}
		}
		visible = append(visible, row)
	}
	payload["fields"] = visible
	children, _ := payload["childRelationships"].([]map[string]any)
	relationships := make([]map[string]any, 0, len(children))
	for _, row := range children {
		child, _ := row["childSObject"].(string)
		key, _ := row["field"].(string)
		if a.Object(child, "isAccessible") && a.ReadField(child, key) {
			relationships = append(relationships, row)
		}
	}
	payload["childRelationships"] = relationships
}
