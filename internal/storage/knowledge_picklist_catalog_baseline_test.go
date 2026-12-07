package storage

import "testing"

// Describe-only captures must not alter the shared definitions used by DML,
// SOQL, Visualforce and other consumers.
func TestKnowledgePicklistSharedCatalogKeepsBaseline(t *testing.T) {
	for _, features := range [][]string{nil, {"Knowledge", "KnowledgeEnabled"}, {"MultiCurrency"}} {
		for _, tc := range []struct {
			object, field, value string
			want                 bool
		}{
			{"ListView", "SobjectType", "Knowledge__ka", false},
			{"ListView", "SobjectType", "Knowledge__kav", false},
			{"RecordType", "SobjectType", "Knowledge__kav", true},
		} {
			d := ObjectDefinition{APIName: tc.object}
			EnsureStandardObjectFieldsForFeatures(&d, features)
			name, ok := ResolveFieldName(d, "", tc.field)
			if !ok {
				t.Fatalf("missing %s.%s", tc.object, tc.field)
			}
			found := false
			for _, value := range d.Fields[name].PicklistValues {
				if value.Value == tc.value {
					found = true
				}
			}
			if found != tc.want {
				t.Errorf("features %v: %s.%s %s present=%t, base=%t", features, tc.object, tc.field, tc.value, found, tc.want)
			}
		}
	}
}

// Existing projection tests operate on a private definition, as a describe does.
func ensureKnowledgePicklistTestProjection(d *ObjectDefinition, features []string) {
	EnsureStandardObjectFieldsForFeatures(d, features)
	for name, field := range d.Fields {
		field.PicklistValues = StandardFeaturePicklistDescribeValues(*d, field, field.PicklistValues)
		d.Fields[name] = field
	}
}
