package server

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func restSchemaQueryRoot(name string) bool {
	switch strings.ToLower(name) {
	case "user", "mutingpermissionset", "permissionsetgroupcomponent":
		return true
	}
	return false
}

func restSchemaQueryObject(query soql.Query) bool {
	if restSchemaQueryRoot(query.Object) {
		return true
	}
	if strings.EqualFold(query.Object, "Account") {
		for _, field := range query.Fields {
			parent, _, _ := strings.Cut(field, ".")
			if strings.EqualFold(parent, "CreatedBy") {
				return true
			}
		}
	}
	return false
}

func (s *Server) restSchemaQueryRequest(r *http.Request, parts []string) bool {
	if !capturedRESTEmptyGET(r) {
		return false
	}
	tooling := len(parts) == 5 && parts[3] == "tooling" && parts[4] == "query"
	if !tooling && (len(parts) != 4 || (parts[3] != "query" && parts[3] != "queryAll")) {
		return false
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(values) != 1 || len(values["q"]) != 1 {
		return false
	}
	q, err := soql.Parse(values.Get("q"))
	if err != nil {
		return false
	}
	if strings.EqualFold(q.Object, "Profile") && s.plainDeveloperRESTUsers() {
		return true
	}
	if tooling && strings.EqualFold(q.Object, "Account") {
		return true
	}
	return len(r.Header.Values("Sforce-Query-Options")) == 0 && (restSchemaQueryObject(q) || tooling && (strings.EqualFold(q.Object, "ApexClass") || strings.EqualFold(q.Object, "ApexClassMember")))
}

// A qualified field can occur in a filter, aggregate or sort without being
// selected. Field availability follows its target User definition on every
// accepted query, including relationships reached from other sObjects.
func restQueryUsesUserSchema(q soql.Query) bool {
	if strings.EqualFold(q.Object, "User") || strings.EqualFold(q.Object, "Account") && restSchemaQueryObject(q) {
		return true
	}
	return q.ReferencesFieldPath(func(path string) bool {
		i := strings.LastIndexByte(path, '.')
		if i < 0 {
			return false
		}
		field := path[i+1:]
		if strings.EqualFold(field, "UserPreferencesHideLegacyRetirementModal") {
			return true
		}
		for name := range userRESTFieldIntroductions {
			if strings.EqualFold(name, field) {
				return true
			}
		}
		return false
	})
}

// REST and Tooling resolve fields against different describe inventories. A
// local definition makes validation and FIELDS expansion use the same schema.
func restSchemaQueryView(org storage.OrgState, query soql.Query, version string, tooling, userFields bool) storage.OrgState {
	permissionFields := strings.EqualFold(query.Object, "MutingPermissionSet") || strings.EqualFold(query.Object, "PermissionSetGroupComponent")
	if !userFields && !permissionFields {
		return org
	}
	org = org.CloneObjectsShallow(2)
	if _, ok := org.Objects[query.Object]; !ok {
		storage.EnsureLazyStandardObject(&org, query.Object)
	}
	if userFields {
		applyRESTUserQuerySchema(org, version, tooling)
	}
	if permissionFields {
		for _, name := range []string{"PermissionSet", "MutingPermissionSet"} {
			object, ok := org.Objects[name]
			if !ok {
				continue
			}
			old := object.Definition.Fields
			var fields map[string]storage.Field
			for field := range old {
				if storage.StandardRESTDescribeFieldVisible(name, field, strings.TrimPrefix(version, "v")) {
					continue
				}
				if fields == nil {
					fields = maps.Clone(old)
				}
				delete(fields, field)
			}
			if fields != nil {
				object.Definition.Fields = fields
				org.Objects[name] = object
			}
		}
	}
	org.ClearRuntimeSchemaStamp()
	return org
}

func applyRESTUserQuerySchema(org storage.OrgState, version string, tooling bool) {
	user, ok := org.Objects["User"]
	if !ok {
		return
	}
	profile, _ := storage.StandardDescribeCaptureProfile(org.ResolvedFeaturesReadOnly())
	if !tooling && profile != "P0" {
		return
	}
	if !tooling {
		user.Definition = restUserDefinition(user.Definition, version)
		org.Objects["User"] = user
		return
	}
	names := []string{"Id", "FirstName", "LastName", "Name", "Username", "WorkspaceId"}
	fields := make(map[string]storage.Field, len(names))
	for _, name := range names {
		field := user.Definition.Fields[name]
		field.APIName = name
		fields[name] = field
	}

	user.Definition.Fields = fields
	org.Objects["User"] = user
}

func rejectOlderFieldsFunction(w http.ResponseWriter, query soql.Query, source, version string) bool {
	if query.FieldsFunctionOffset == 0 || capturedRESTMajor(version) != 50 {
		return false
	}
	message := restQueryErrorAt(source, query.FieldsFunctionOffset, "The SOQL FIELDS function is not supported in this version of the API")
	writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "UNSUPPORTED_API_VERSION", Message: message}})
	return true
}

func writeRESTSchemaQueryError(w http.ResponseWriter, q soql.Query, source string, err error) bool {
	var issue *soql.QueryError
	if !errors.As(err, &issue) || issue.MissingColumn == "" {
		return false
	}
	line, column, ok := soql.QueryFieldPosition(source, issue.MissingColumn)
	if !ok {
		return false
	}
	offset := 0
	for i := 1; i < line; i++ {
		offset += strings.IndexByte(source[offset:], '\n') + 1
	}
	offset += column - 1
	message := issue.Message
	if slices.ContainsFunc(q.GroupBy, func(field string) bool { return strings.EqualFold(field, issue.MissingColumn) }) {
		message = fmt.Sprintf("Invalid field: '%s'", issue.MissingColumn)
	}
	writeSalesforceError(w, errInvalidField, restQueryErrorAt(source, offset, message))
	return true
}
