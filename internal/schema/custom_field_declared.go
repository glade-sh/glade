package schema

import (
	"slices"
	"strings"
)

// ActivityFieldObjects have no custom fields of their own: they have those of
// Activity.
var ActivityFieldObjects = []string{"Task", "Event", "OpenActivity", "ActivityHistory", "LookedUpFromActivity"}

// customFieldOwners returns the objects whose custom fields object has.
func customFieldOwners(object string) []string {
	if slices.ContainsFunc(ActivityFieldObjects, func(name string) bool { return strings.EqualFold(name, object) }) {
		return []string{object, "Activity"}
	}
	return []string{object}
}

// CustomFieldDeclared reports whether object has the custom field: declared on
// it, shared from Activity, or one part of a declared geolocation field.
// fieldType looks up the type of a field declared on exactly one object. Every
// check that rejects an undeclared custom name must decide it here. The parts
// of a custom Address are declared fields (custom_address_fields.go).
//
// NATIVE custom_field_uses internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func CustomFieldDeclared(object, field string, fieldType func(object, field string) (string, bool)) bool {
	compound := ""
	for _, part := range []string{"__latitude__s", "__longitude__s"} {
		if base, ok := strings.CutSuffix(strings.ToLower(field), part); ok && base != "" {
			compound = base + "__c"
		}
	}
	for _, owner := range customFieldOwners(object) {
		if _, ok := fieldType(owner, field); ok {
			return true
		}
		if compound == "" {
			continue
		}
		if typ, ok := fieldType(owner, compound); ok && strings.EqualFold(strings.TrimSpace(typ), "Location") {
			return true
		}
	}
	return false
}
