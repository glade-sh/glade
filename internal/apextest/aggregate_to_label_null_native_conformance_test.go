package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// The fast-grid probe fixture-6dadf5652c139dd93e5f reuses the Cedar project.
// Its null translated projections are absent from populated maps at API
// 50–66. At API 67–68 the ungranted custom field stops the same source at DML.
func TestAggregateToLabelNullProjectionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/flow_tolabel_residuals"
	const source = "VersionProbe03ae9821be8a.cls"
	const testClass = "VersionProbe03ae9821be8a"
	rows := readNativeTSV(t, filepath.Join(fixture, "tier2-aggregate-label-null.tsv"))
	if len(rows) != 19 {
		t.Fatalf("read %d native rows, want 19", len(rows))
	}
	probe := readFixtureFile(t, filepath.Join(fixture, source))
	for _, row := range rows {
		t.Run(row["api"], func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(filepath.Join(fixture, "project", "force-app"))); err != nil {
				t.Fatal(err)
			}
			api := row["api"]
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			classDir := filepath.Join(root, "force-app", "main", "default", "classes")
			writeFile(t, filepath.Join(classDir, source), probe)
			classes, err := fs.Glob(os.DirFS(classDir), "*.cls")
			if err != nil {
				t.Fatal(err)
			}
			classMetadata := `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`
			for _, class := range classes {
				writeFile(t, filepath.Join(classDir, class+"-meta.xml"), classMetadata)
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{testClass}, SelectedMethod: row["method"], NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one selected probe: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != row["type"] || problem.ResultMessage() != row["message"] {
				t.Fatalf("native type=%s message=%q; Glade=%+v", row["type"], row["message"], problem)
			}
		})
	}
}
