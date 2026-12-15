package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// NATIVE see_all_data_historical/org.tsv:2-3: the saved test class compiles
// and its method passes at the stated API versions.
func TestHistoricalSeeAllDataNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "sema", "testdata", "see_all_data_historical")
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	source, err := os.ReadFile(filepath.Join(fixture, "source", "HistProbe.cls"))
	if err != nil {
		t.Fatal(err)
	}
	if want := 2 + (68 - 50 + 1); len(rows) != want {
		t.Fatalf("expected %d native rows, got %d", want, len(rows))
	}
	for _, row := range rows {
		row := row
		t.Run(row[1], func(t *testing.T) {
			if row[0] != "seeall" || row[2] != "istest" || row[3] != "true" || row[4] != "Passed" || row[6] != row[1] {
				t.Fatalf("unexpected native row: %#v", row)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			class := filepath.Join(root, "force-app", "main", "default", "classes", "HistProbe.cls")
			writeFile(t, class, string(source))
			writeFile(t, class+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, row[1]))
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native class compiled: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			result := Run(index, Options{SelectedClasses: []string{"HistProbe"}, NoDiskCache: true, Parallelism: 1})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 || result.Suites[0].Cases[0].Problem != nil {
				t.Fatalf("native test passed: %+v", result.Summary())
			}
		})
	}
}
