package server

import (
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

const profileAPIAuthPermission = "PermissionsUseAnyApiAuth"

// Tooling validates every reference against the restricted field inventory,
// including predicates and sort expressions that do not appear in SELECT.
func toolingProfileQueryView(org storage.OrgState) storage.OrgState {
	profile := org.Objects["Profile"]
	if _, present := profile.Definition.Fields[profileAPIAuthPermission]; !present {
		return org
	}
	org = org.CloneObjectsShallow(0)
	profile.Definition.Fields = maps.Clone(profile.Definition.Fields)
	delete(profile.Definition.Fields, profileAPIAuthPermission)
	org.Objects["Profile"] = profile
	org.ClearRuntimeSchemaStamp()
	return org
}

func unavailableToolingProfileRelation(query soql.Query) bool {
	return query.ReferencesFieldPath(func(path string) bool {
		relationship, _, qualified := strings.Cut(path, ".")
		return qualified && strings.EqualFold(relationship, "Profile")
	})
}

// Explicit Profile fields can be queryable even when omitted from describe.
// Expand FIELDS() from the versioned inventory and validate the authored BY
// clauses against the field capabilities from the org's Profile definition.
func prepareRESTProfileQuery(query *soql.Query, source, api string, definition storage.ObjectDefinition) error {
	for _, name := range query.GroupBy {
		if field, ok := profileClauseField(definition, name); ok && !storage.FieldFlagValue(field.Groupable, true) {
			return profileClauseError(source, "GROUP", name, "grouped")
		}
	}
	for _, order := range query.Order {
		if field, ok := profileClauseField(definition, order.Field); ok && !storage.FieldFlagValue(field.Sortable, true) {
			return profileClauseError(source, "ORDER", order.Field, "sorted")
		}
	}
	if query.FieldsFunctionOffset == 0 {
		return nil
	}
	definition.Fields = maps.Clone(definition.Fields)
	for name := range definition.Fields {
		if !storage.StandardRESTDescribeFieldVisible(definition.APIName, name, api) {
			delete(definition.Fields, name)
		}
	}
	expanded, err := query.ExpandFieldsFunctions(definition, query.Fields)
	if err == nil {
		query.Fields = expanded
	}
	return err
}

func profileClauseField(definition storage.ObjectDefinition, path string) (storage.Field, bool) {
	name := path
	if root, leaf, qualified := strings.Cut(path, "."); qualified && strings.EqualFold(root, definition.APIName) {
		name = leaf
	}
	canonical, ok := storage.ResolveFieldName(definition, "", name)
	if !ok {
		return storage.Field{}, false
	}
	field, ok := definition.Fields[canonical]
	return field, ok
}

func profileClauseError(source, clause, field, action string) error {
	message := fmt.Sprintf("field '%s' can not be %s in a query call", field, action)
	if offset, ok := soql.QueryClauseFieldOffset(source, clause, field); ok {
		message = restQueryErrorAt(source, offset, message)
	}
	return errors.New(message)
}
