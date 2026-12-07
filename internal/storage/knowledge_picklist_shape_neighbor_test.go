package storage

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"
)

// Uncaptured additional features retain the origin/main catalog entries. The
// legacy catalog lists only RecordType's Knowledge__kav among these two fields.
func TestKnowledgePicklistUncapturedFeatureMatchesBaseline(t *testing.T) {
	for _, features := range [][]string{{"EnableSetPasswordInApi"}, {"KnowledgeEnabled", "EnableSetPasswordInApi"}} {
		for _, tc := range []struct {
			object, field string
			present       bool
		}{{"RecordType", "SobjectType", true}, {"ListView", "SobjectType", false}} {
			d := ObjectDefinition{APIName: tc.object}
			EnsureStandardObjectFieldsForFeatures(&d, features)
			name, ok := ResolveFieldName(d, "", tc.field)
			if !ok {
				t.Fatal("missing field")
			}
			found := false
			for _, entry := range d.Fields[name].PicklistValues {
				if entry.Value == "Knowledge__kav" {
					found = true
				}
			}
			if found != tc.present {
				t.Errorf("%v %s.%s Knowledge__kav present=%t, baseline=%t", features, tc.object, tc.field, found, tc.present)
			}
		}
	}
}

// This digest is the serialized picklist inventory of these fields at
// origin/main with each uncaptured feature profile.
func TestKnowledgePicklistUncapturedShapeSerialization(t *testing.T) {
	const originMain = "5212e317b6bbe0345a7278826f8a6608d28ac96f09dcfc1cbd03f167bab2cbfc"
	for _, features := range [][]string{{"EnableSetPasswordInApi"}, {"KnowledgeEnabled", "EnableSetPasswordInApi"}} {
		var values [][]PicklistValue
		for _, tc := range []struct{ object, field string }{{"ListView", "SobjectType"}, {"ListViewChart", "SobjectType"}, {"Macro", "StartingContext"}, {"ObjectPermissions", "SobjectType"}, {"RecordType", "SobjectType"}, {"UserListView", "SobjectType"}, {"WebLink", "PageOrSobjectType"}} {
			d := ObjectDefinition{APIName: tc.object}
			EnsureStandardObjectFieldsForFeatures(&d, features)
			name, ok := ResolveFieldName(d, "", tc.field)
			if !ok {
				t.Fatalf("missing %s.%s", tc.object, tc.field)
			}
			values = append(values, d.Fields[name].PicklistValues)
		}
		data, err := json.Marshal(values)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != originMain {
			t.Errorf("features %v: got %s, origin/main %s", features, got, originMain)
		}
	}
}
