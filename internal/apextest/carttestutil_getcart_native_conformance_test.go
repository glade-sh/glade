package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestCartTestUtilGetCartNativeConformance replays source-bound native test
// rows for the same saved Apex method at APIs 50.0–68.0.
func TestCartTestUtilGetCartNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/carttestutil_getcart"
	const class = "VersionProbe2f21eadb8ec0"
	source, err := os.ReadFile(filepath.Join(dir, class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 || !slices.Equal(rows[0], []string{"api", "debug"}) {
		t.Fatalf("invalid native observations: %v", err)
	}
	for i, row := range rows[1:] {
		api, want := row[0], row[1]
		if api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("unexpected native source API %q", api)
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			var got []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "probe", Parallelism: 1, NoDiskCache: true,
				debugSink: func(_, _ string, lines []string) { got = append(got, lines...) },
			})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("saved Apex test failed: %+v", run.Suites)
			}
			if !slices.Equal(got, []string{want}) {
				t.Fatalf("native=%q; Glade=%q", want, got)
			}
		})
	}
}
