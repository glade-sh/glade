package apextest

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestStagedRecordColumnsMatchNative runs every captured class against the
// staged external record's Name, Payload and SourceName columns: typed and dynamic
// assignment, describe, required and length errors, filters, generated names, update and delete.
//
// NATIVE staged-record-columns staged_record_columns/org.tsv:46 istest 68.0
// NATIVE staged-record-columns staged_record_columns/org.tsv:48 istest 68.0
func TestStagedRecordColumnsMatchNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "staged_record_columns")
	want := map[string]map[string]string{}
	var ids []string
	for i, row := range readProfileOrderTSV(t, filepath.Join(root, "org.tsv")) {
		if i == 0 {
			continue
		}
		if want[row[0]] == nil {
			want[row[0]] = map[string]string{}
			ids = append(ids, row[0])
		}
		want[row[0]][row[1]] = row[5]
	}
	sort.Strings(ids)
	if len(ids) != 16 {
		t.Fatalf("captured classes = %d, want 16", len(ids))
	}
	for _, api := range []string{"66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			project := t.TempDir()
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(project, "glade.yml"), "org:\n  features: []\n")
			writeFile(t, filepath.Join(project, "config", "project-scratch-def.json"), `{"edition":"Developer","features":[],"settings":{}}`)
			classes := filepath.Join(project, "force-app", "main", "default", "classes")
			var selected []string
			for _, id := range append([]string{"N1StH"}, ids...) {
				if id != "N1StH" && want[id][api] == "" {
					continue // not captured at this API
				}
				// The typed class does not compile where the object is absent.
				if id == "N1StagedTyped" && strings.Contains(want[id][api], "Invalid type: ExtlRecShrStagedRecord") {
					continue
				}
				source, err := os.ReadFile(filepath.Join(root, "classes", id+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(classes, id+".cls"), string(source))
				writeFile(t, filepath.Join(classes, id+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				if id != "N1StH" {
					selected = append(selected, id)
				}
			}
			run := Run(loadTestIndex(t, project), Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
			got := map[string]string{}
			for _, suite := range run.Suites {
				for _, test := range suite.Cases {
					if test.Problem != nil {
						got[suite.Name] = test.MethodName + "=Fail " + test.Problem.Type + ": " + test.Problem.Message
					}
				}
			}
			for _, id := range selected {
				if got[id] != want[id][api] {
					t.Errorf("%s\n Glade  %s\n native %s", id, got[id], want[id][api])
				}
			}
		})
	}
}
