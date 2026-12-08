package storage

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// NATIVE testdata/knowledge_entity_picklists/org.tsv:2 anonymous 57.0
// NATIVE testdata/knowledge_entity_picklists/org.tsv:3 anonymous 58.0
// NATIVE testdata/knowledge_entity_picklists/org.tsv:4 anonymous 59.0
// NATIVE testdata/knowledge_entity_picklists/org.tsv:5 anonymous 68.0
// NATIVE testdata/knowledge_entity_picklists/org.tsv:6 anonymous 57.0
// NATIVE testdata/knowledge_entity_picklists/org.tsv:7 anonymous 58.0
// NATIVE testdata/knowledge_entity_picklists/org.tsv:8 anonymous 59.0
// NATIVE testdata/knowledge_entity_picklists/org.tsv:9 anonymous 68.0
func TestStandardKnowledgeEntityPicklistsFollowOrgFeature(t *testing.T) {
	cases := []struct {
		object, field string
		values        []string
	}{
		{"ListView", "SobjectType", []string{"Knowledge__ka", "Knowledge__kav"}},
		{"ListViewChart", "SobjectType", []string{"Knowledge__ka", "Knowledge__kav"}},
		{"Macro", "StartingContext", []string{"Knowledge__kav"}},
		{"ObjectPermissions", "SobjectType", []string{"Knowledge__ka", "Knowledge__kav"}},
		{"RecordType", "SobjectType", []string{"Knowledge__kav"}},
		{"UserListView", "SobjectType", []string{"Knowledge__ka", "Knowledge__kav"}},
		{"WebLink", "PageOrSobjectType", []string{"Knowledge__kav"}},
	}
	for _, tc := range cases {
		t.Run(tc.object, func(t *testing.T) {
			for _, enabled := range []bool{false, true} {
				var features []string
				if enabled {
					features = []string{"Knowledge", "KnowledgeEnabled"}
				}
				definition := ObjectDefinition{APIName: tc.object}
				ensureKnowledgePicklistTestProjection(&definition, features)
				name, ok := ResolveFieldName(definition, "", tc.field)
				if !ok {
					t.Fatalf("missing field %s", tc.field)
				}
				for _, want := range tc.values {
					found := false
					for _, entry := range definition.Fields[name].PicklistValues {
						if entry.Value == want {
							found = true
						}
					}
					if found != enabled {
						t.Errorf("%s.%s %s present=%t with Knowledge=%t", tc.object, tc.field, want, found, enabled)
					}
				}
			}
		})
	}
}

// NATIVE testdata/knowledge_entity_picklists/org.tsv:2-9 anonymous 57.0, 58.0, 59.0, 68.0
func TestStandardKnowledgeEntityPicklistUncapturedValuesAbsent(t *testing.T) {
	fields := []struct{ object, field string }{
		{"ListView", "SobjectType"}, {"ListViewChart", "SobjectType"},
		{"Macro", "StartingContext"}, {"ObjectPermissions", "SobjectType"},
		{"RecordType", "SobjectType"}, {"UserListView", "SobjectType"},
		{"WebLink", "PageOrSobjectType"},
	}
	absent := map[string]bool{"Knowledge__Feed": true, "Knowledge__ViewStat": true, "Knowledge__VoteStat": true, "Tab.Knowledge__kav": true}
	for _, tc := range fields {
		for _, features := range [][]string{nil, {"Knowledge", "KnowledgeEnabled"}} {
			definition := ObjectDefinition{APIName: tc.object}
			ensureKnowledgePicklistTestProjection(&definition, features)
			name, ok := ResolveFieldName(definition, "", tc.field)
			if !ok {
				t.Fatalf("missing %s.%s", tc.object, tc.field)
			}
			for _, entry := range definition.Fields[name].PicklistValues {
				if absent[entry.Value] {
					t.Errorf("%s.%s contains %s for features %v", tc.object, tc.field, entry.Value, features)
				}
			}
		}
	}
}

// NATIVE testdata/knowledge_entity_picklists/org.tsv:2-9 anonymous 57.0, 58.0, 59.0, 68.0
func TestStandardKnowledgeEntityPicklistLabelsAndOrder(t *testing.T) {
	want := map[string]string{"ObjectPermissions": "Knowledge", "Macro": "Knowledge"}
	for _, tc := range []struct{ object, field string }{
		{"ListView", "SobjectType"}, {"Macro", "StartingContext"},
		{"ObjectPermissions", "SobjectType"}, {"RecordType", "SobjectType"}, {"WebLink", "PageOrSobjectType"},
	} {
		for _, features := range [][]string{{"Knowledge", "KnowledgeEnabled"}} {
			definition := ObjectDefinition{APIName: tc.object}
			ensureKnowledgePicklistTestProjection(&definition, features)
			name, _ := ResolveFieldName(definition, "", tc.field)
			seen := map[string]int{}
			var values []string
			for _, entry := range definition.Fields[name].PicklistValues {
				values = append(values, entry.Value)
				if entry.Value == "Knowledge__kav" || entry.Value == "Knowledge__ka" {
					seen[entry.Value]++
					if entry.Label != want[tc.object] || !entry.Active || entry.Default {
						t.Errorf("%s.%s %s entry %+v", tc.object, tc.field, entry.Value, entry)
					}
					if null := StandardPicklistLabelIsNull(definition, definition.Fields[name], entry.Value); null != (want[tc.object] == "") {
						t.Errorf("%s.%s %s null label=%t", tc.object, tc.field, entry.Value, null)
					}
				}
			}
			if seen["Knowledge__kav"] != 1 {
				t.Errorf("%s.%s lists Knowledge__kav %d times for %v", tc.object, tc.field, seen["Knowledge__kav"], features)
			}
			for i := 1; i < len(values); i++ {
				if strings.ToLower(values[i-1]) > strings.ToLower(values[i]) && (values[i] == "Knowledge__ka" || values[i] == "Knowledge__kav") {
					t.Errorf("%s.%s %s out of order after %s", tc.object, tc.field, values[i], values[i-1])
				}
			}
		}
	}
	if StandardPicklistLabelIsNull(ObjectDefinition{APIName: "ObjectPermissions"}, Field{APIName: "SobjectType"}, "Knowledge__kav") || StandardPicklistLabelIsNull(ObjectDefinition{APIName: "ListView"}, Field{APIName: "SobjectType"}, "Account") {
		t.Error("null label reported for an entry without a null row")
	}
}

func TestStandardKnowledgeEntityPicklistFeatureChangeRepairs(t *testing.T) {
	definition := ObjectDefinition{APIName: "ListView"}
	ensureKnowledgePicklistTestProjection(&definition, []string{"Knowledge", "KnowledgeEnabled"})
	definition = definition.Clone()
	ensureKnowledgePicklistTestProjection(&definition, nil)
	name, _ := ResolveFieldName(definition, "", "SobjectType")
	for _, entry := range definition.Fields[name].PicklistValues {
		if entry.Value == "Knowledge__kav" || entry.Value == "Knowledge__ka" {
			t.Fatalf("feature removal kept %s", entry.Value)
		}
	}

}

func TestStandardKnowledgeEntityPicklistConfiguredListUntouched(t *testing.T) {
	definition := ObjectDefinition{APIName: "ListView"}
	ensureKnowledgePicklistTestProjection(&definition, nil)
	name, _ := ResolveFieldName(definition, "", "SobjectType")
	field := definition.Fields[name]
	field.PicklistValues = []PicklistValue{{Value: "Account", Active: true}}
	field.PicklistValuesConfigured = true
	definition.Fields[name] = field
	field = definition.Fields[name]
	field.PicklistValues = StandardFeaturePicklistDescribeValues(definition, field, field.PicklistValues)
	definition.Fields[name] = field
	if got := definition.Fields[name].PicklistValues; len(got) != 1 || got[0].Value != "Account" {
		t.Fatalf("configured picklist changed: %+v", got)
	}
}

// An unspecified org shape has no capture, so it keeps what the generated schema
// listed before the gate: Knowledge__kav on RecordType.SobjectType only.
func TestStandardKnowledgeEntityPicklistUnspecifiedShapeUnchanged(t *testing.T) {
	for _, tc := range []struct {
		object, field string
		listed        bool
	}{{"ListView", "SobjectType", false}, {"RecordType", "SobjectType", true}} {
		definition := ObjectDefinition{APIName: tc.object}
		EnsureStandardObjectFieldsForFeatures(&definition, nil)
		// Switching to the unspecified shape after an explicit one re-lists the legacy entry.
		ensureKnowledgePicklistTestProjection(&definition, []string{project.UnspecifiedStandardFieldShape})
		name, _ := ResolveFieldName(definition, "", tc.field)
		found := false
		for _, entry := range definition.Fields[name].PicklistValues {
			found = found || entry.Value == "Knowledge__kav"
		}
		if found != tc.listed {
			t.Errorf("%s.%s lists Knowledge__kav=%t in the unspecified shape, want %t", tc.object, tc.field, found, tc.listed)
		}
	}
}
