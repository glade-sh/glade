package storage

import (
	"encoding/csv"
	"os"
	"strings"
	"testing"
)

// NATIVE testdata/knowledge_entity_picklists/org.tsv:10-66 anonymous 50.0-68.0.
// NATIVE ../apextest/testdata/conformance/g2p_knowledge/org.tsv:3-40 anonymous 50.0-68.0.
// In a Developer scratch definition, enableKnowledge alone produced the
// same seven picklists as the enabled shape below at every captured version.
// The REST AIInsightValue.SobjectType first touch at 57.0 listed four values,
// but three same-org repeats omitted them: knowledge_entity_picklist_rest_repeat/
// org.tsv:2-5. The seven-field projection does not model the transient values.
func TestKnowledgePicklistVersionNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/knowledge_entity_picklists/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	fields := []string{"ListView.SobjectType", "ListViewChart.SobjectType", "Macro.StartingContext", "ObjectPermissions.SobjectType", "RecordType.SobjectType", "UserListView.SobjectType", "WebLink.PageOrSobjectType"}
	wanted := map[string]bool{"Knowledge__ka": true, "Knowledge__kav": true, "Knowledge__Feed": true, "Knowledge__ViewStat": true, "Knowledge__VoteStat": true, "Tab.Knowledge__kav": true}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 10 || row[2] == "" || row[3] != "anonymous" {
			t.Fatalf("invalid row %v", row)
		}
		shape, api := row[0], row[2]
		if row[4] != "True" || row[5] != "True" || row[9] != "0" {
			t.Fatalf("unclean row %s %s", shape, api)
		}
		var features []string
		switch shape {
		case "enabled":
			features = []string{"Knowledge", "KnowledgeEnabled"}
		case "control":
		case "currency":
			features = []string{"MultiCurrency"}
		default:
			t.Fatalf("unknown shape %q", shape)
		}
		cells := map[string]string{}
		for _, cell := range strings.Split(row[6], ";") {
			name, value, ok := strings.Cut(cell, "=")
			if ok {
				cells[name] = value
			}
		}
		for _, path := range fields {
			object, field, _ := strings.Cut(path, ".")
			d := ObjectDefinition{APIName: object}
			ensureKnowledgePicklistTestProjection(&d, features)
			name, ok := ResolveFieldName(d, "", field)
			if !ok {
				t.Fatalf("missing %s", path)
			}
			actual := map[string]string{}
			for _, entry := range d.Fields[name].PicklistValues {
				if !wanted[entry.Value] {
					continue
				}
				label := entry.Label
				if StandardPicklistLabelIsNull(d, d.Fields[name], entry.Value) {
					label = "null"
				}
				actual[entry.Value] = label + ":" + boolText(entry.Active) + ":" + boolText(entry.Default)
			}
			expected := map[string]string{}
			for _, entry := range strings.Split(cells[path], ",") {
				if entry == "" {
					continue
				}
				value, facets, ok := strings.Cut(entry, ":")
				if !ok {
					t.Fatalf("bad native entry %s", entry)
				}
				expected[value] = facets
			}
			if len(actual) != len(expected) {
				t.Errorf("%s %s %s: got %v, native %v", shape, api, path, actual, expected)
				continue
			}
			for value, facets := range expected {
				if actual[value] != facets {
					t.Errorf("%s %s %s %s: got %q, native %q", shape, api, path, value, actual[value], facets)
				}
			}
		}
		seen[shape+"/"+api] = true
	}
	if len(seen) != 57 {
		t.Fatalf("covered %d shape/version pairs, want 57", len(seen))
	}
}

func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
