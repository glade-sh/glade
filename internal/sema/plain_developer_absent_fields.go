package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// Standard fields the plain Developer shape lacks (plain_developer_absent in
// the storage field policy) do not exist on any compile route: SOQL and SOSL
// field references, Apex member access, assignment targets and static field
// tokens.
//
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:2-77 anonymous 50.0-68.0
// NATIVE plain_developer_absent_field_saved_routes internal/apextest/testdata/conformance/plain_developer_absent_field_saved_routes/deploy.tsv:2-49 deploy 50.0-68.0

// semaPlainDeveloperAbsentField reports a field the declared plain Developer
// shape lacks and the project does not declare itself.
func (a *Analyzer) semaPlainDeveloperAbsentField(object, field string, model *semaTypeMemberView) bool {
	features := model.state.base.orgShapeFeatures
	if !storage.StandardFieldAbsentFromDeveloperShape(object, field, features) || semaProjectTypeShadowsPlatform(model, object) {
		return false
	}
	definition := a.standardConstructorDefinition(object, features, model)
	_, declared := storage.ResolveFieldName(definition, "", field)
	return !declared
}

// plainDeveloperAbsentField is the query-checker twin of
// semaPlainDeveloperAbsentField.
func (c querySemanticsChecker) plainDeveloperAbsentField(object, field string) bool {
	return !strings.Contains(field, ".") && storage.StandardFieldAbsentFromDeveloperShape(object, field, c.shapeFeatures) &&
		c.featureFieldUnavailable(object, field)
}

// plainDeveloperAbsentColumn renders the native missing-column problem: the
// excerpt column counts from the first query character and the Apex caret
// is the opening bracket, on the anonymous, class and trigger routes alike.
func (c querySemanticsChecker) plainDeveloperAbsentColumn(ctx queryTextContext, code, message, token string, offset int) diagnostic.Diagnostic {
	item := ctx.nativeMissingColumnDiagnostic(message, token, offset, c.anonymousRoute)
	item.Code = code
	return item
}

// plainDeveloperAbsentGroupedSelection answers a grouped query that both
// selects and groups by an absent field: native reports one
// "Invalid field: '<Field>'" at the selected field.
func (c querySemanticsChecker) plainDeveloperAbsentGroupedSelection(objectName string, query soql.Query, ctx queryTextContext, cursor int) (diagnostic.Diagnostic, bool) {
	for _, group := range query.GroupBy {
		field := semaSOQLFieldReference(group)
		if !c.plainDeveloperAbsentField(objectName, field) {
			continue
		}
		for _, selected := range query.Fields {
			if !strings.EqualFold(semaSOQLFieldReference(selected), field) {
				continue
			}
			offset := findQueryIdentifier(ctx.queryText, selected, cursor)
			return c.plainDeveloperAbsentColumn(ctx, "GLADESEMA_QUERY_FIELD", "Invalid field: '"+field+"'", selected, offset), true
		}
	}
	return diagnostic.Diagnostic{}, false
}

// plainDeveloperAbsentToLabel answers toLabel(<Field>) over an absent field.
func (c querySemanticsChecker) plainDeveloperAbsentToLabel(objectName, selected string, ctx queryTextContext, cursor int) (diagnostic.Diagnostic, bool) {
	inner, ok := semaToLabelArgument(selected)
	if !ok || !c.plainDeveloperAbsentField(objectName, inner) {
		return diagnostic.Diagnostic{}, false
	}
	offset := findQueryIdentifier(ctx.queryText, inner, cursor)
	return c.plainDeveloperAbsentColumn(ctx, "GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(inner, objectName), inner, offset), true
}

func semaToLabelArgument(selected string) (string, bool) {
	selected = strings.TrimSpace(selected)
	open := strings.IndexByte(selected, '(')
	if open < 0 || !strings.EqualFold(strings.TrimSpace(selected[:open]), "toLabel") {
		return "", false
	}
	end := strings.IndexByte(selected, ')')
	if end < open {
		return "", false
	}
	return strings.TrimSpace(selected[open+1 : end]), true
}

// plainDeveloperAbsentParentLeaf resolves a one-hop parent path whose leaf
// is absent, when the relationship's own object carries only partial field
// metadata (a saved project that references the standard object).
func (c querySemanticsChecker) plainDeveloperAbsentParentLeaf(objectName string, parts []string) (string, bool) {
	if len(parts) != 2 {
		return "", false
	}
	_, target, ok := c.relationshipField(objectName, parts[0])
	if !ok || !c.plainDeveloperAbsentField(target, parts[1]) {
		return "", false
	}
	return target, true
}

// semaPlainDeveloperAbsentFieldReference finds an absent field named by a
// static token (Object.Field, Schema.SObjectType.Object.fields.Field) or read
// through one relationship hop of a typed variable (record.Parent.Field). It
// returns the field and its offset within name.
func (a *Analyzer) semaPlainDeveloperAbsentFieldReference(typ typesys.TypeSymbol, name string, scope irSemaScope, model *semaTypeMemberView) (string, int, bool) {
	parts := strings.Split(strings.TrimSpace(name), ".")
	leaf := parts[len(parts)-1]
	offset := len(name) - len(leaf)
	var object string
	switch {
	case len(parts) == 2:
		if _, scoped := scope.lookup(parts[0]); scoped || scope.hasNonFieldBinding(parts[0]) {
			return "", 0, false
		}
		members, ok := model.lookup(normalizeName(parts[0]))
		if !ok || !members.sobject {
			return "", 0, false
		}
		object = members.name
	case len(parts) == 5 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[1], "SObjectType") && strings.EqualFold(parts[3], "fields"):
		if _, scoped := scope.lookup("Schema"); scoped || semaProjectTypeShadowsPlatform(model, "Schema") {
			return "", 0, false
		}
		members, ok := model.lookup(normalizeName(parts[2]))
		if !ok || !members.sobject {
			return "", 0, false
		}
		object = members.name
		if a.unavailablePermissionToken(typ, object, leaf, model) {
			return leaf, offset, true
		}
	case len(parts) == 3:
		root, ok := scope.lookup(parts[0])
		if !ok {
			return "", 0, false
		}
		relationship, ok := semaResolveField(model, root, parts[1], make(map[string]bool))
		if !ok {
			return "", 0, false
		}
		members, ok := model.lookup(normalizeName(relationship.member.Type))
		if !ok || !members.sobject {
			return "", 0, false
		}
		object = members.name
	default:
		return "", 0, false
	}
	if !a.semaPlainDeveloperAbsentField(object, leaf, model) {
		return "", 0, false
	}
	return leaf, offset, true
}

// semaSOQLRowType is the record type of an inline query used as a single
// row ([SELECT ... FROM Object].Field).
func semaSOQLRowType(listType string) string {
	if inner, ok := strings.CutPrefix(listType, "List<"); ok {
		return strings.TrimSuffix(inner, ">")
	}
	return listType
}
