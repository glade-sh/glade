package storage

import "testing"

// The REST-only null labels must not reach the Apex label helper: a legacy
// RecentlyViewed.Type Knowledge__kav entry keeps its label in anonymous Apex.
func TestKnowledgeRESTOnlyNullLabelsStayOffApexHelper(t *testing.T) {
	d := ObjectDefinition{APIName: "RecentlyViewed"}
	ensureKnowledgePicklistTestProjection(&d, []string{"Knowledge", "KnowledgeEnabled"})
	name, _ := ResolveFieldName(d, "", "Type")
	field := d.Fields[name]
	if StandardPicklistLabelIsNull(d, field, "Knowledge__kav") {
		t.Fatal("Apex label helper reports a null label for RecentlyViewed.Type Knowledge__kav")
	}
	if !StandardKnowledgeRESTOnlyLabelIsNull(d, field, "Knowledge__kav", 67) {
		t.Fatal("REST helper lacks the captured null label")
	}
	existing := []PicklistValue{{Value: "Knowledge__kav", Label: "Legacy", Active: true}}
	for _, features := range [][]string{{"Knowledge", "KnowledgeEnabled"}, nil} {
		e := ObjectDefinition{APIName: "RecentlyViewed"}
		ensureKnowledgePicklistTestProjection(&e, features)
		got := StandardKnowledgeRESTOnlyDescribeValues(e, field, existing, 67)
		found := false
		for _, v := range got {
			if v.Value == "Knowledge__kav" {
				found = v.Label == "Legacy"
			}
		}
		if !found {
			t.Fatalf("features %v changed the existing entry: %v", features, got)
		}
	}
}
