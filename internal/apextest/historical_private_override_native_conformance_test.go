package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// NATIVE historical_semantic_gates/org.tsv:privateoverride: the two saved
// classes compile at APIs 44.0 and 45.0 and the test driver reaches its marker.
// The later captures also cover Salesforce's API 65 visibility requirement.
func TestHistoricalPrivateOverrideNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "sema", "testdata", "historical_semantic_gates")
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	matched := 0
	for _, row := range rows {
		if row[0] != "privateoverride" {
			continue
		}
		row := row
		matched++
		t.Run(row[1], func(t *testing.T) {
			if row[2] != "istest" || row[6] != row[1] {
				t.Fatalf("unexpected native row: %#v", row)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			for _, name := range []string{"HistScope", "ScopeTest"} {
				source, err := os.ReadFile(filepath.Join(fixture, "source", name+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				class := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
				writeFile(t, class, string(source))
				writeFile(t, class+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, row[1]))
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if row[3] == "false" && row[1] != "44.0" && row[1] != "45.0" {
				want, ok := strings.CutPrefix(row[5], "HistScope: ")
				if row[4] != "false" || !ok || !analysis.HasErrors() {
					t.Fatalf("native rejection %q, Glade diagnostics: %v %v", row[5], index.Diagnostics, analysis.Diagnostics)
				}
				for _, diagnostic := range analysis.Diagnostics {
					if diagnostic.NativeMessage == want {
						return
					}
				}
				t.Fatalf("native diagnostic %q missing: %v", want, analysis.Diagnostics)
			}
			if row[3] != "true" || row[4] != "Failed" || !strings.Contains(row[5], "CONTROL_RAN") {
				t.Fatalf("unexpected native row: %#v", row)
			}
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native classes compiled: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			result := Run(index, Options{SelectedClasses: []string{"ScopeTest"}, NoDiskCache: true, Parallelism: 1})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 || result.Suites[0].Cases[0].Problem == nil || !strings.Contains(result.Suites[0].Cases[0].Problem.Message, "CONTROL_RAN") {
				t.Fatalf("native test reached its marker: %+v", result.Summary())
			}
		})
	}
	if matched != 2+17 {
		t.Fatalf("expected 19 private override rows, got %d", matched)
	}
}
