package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestAuthProviderVersionGridNativeConformance replays the count and locator
// observations for fixture-390f9378ec8e78e79be0. Capture lines refer to
// ledger/native-s12-13-14-15of20.jsonl at C0 d16571936ed2.
func TestAuthProviderVersionGridNativeConformance(t *testing.T) {
	const conformance = "testdata/conformance"
	const class = "VersionProbed4a94ba92b20"
	dir := filepath.Join(conformance, "authprovider_version_grid")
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
	if err != nil || len(rows) != 20 || !slices.Equal(rows[0], []string{"source_api", "capture_line", "observation"}) {
		t.Fatalf("invalid native observations: %v", err)
	}
	for i, row := range rows[1:] {
		api, captureLine, observation := row[0], row[1], row[2]
		if api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("unexpected native source API %q", api)
		}
		t.Run(api, func(t *testing.T) {
			project := filepath.Join(conformance, "auth_flow_default_query_callers", "project")
			root := copyNativeBehaviorProject(t, project, api)
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")

			var debug []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "probe", Parallelism: 1, NoDiskCache: true,
				debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("saved Apex test failed: %+v", run.Suites)
			}
			if len(debug) != 1 {
				t.Fatalf("expected one observation, got %q", debug)
			}
			payload, ok := strings.CutPrefix(debug[0], "CAPTURE|")
			var got, want map[string]string
			if !ok || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(observation), &want) != nil || len(want) != 4 {
				t.Fatalf("invalid observation at capture line %s: native=%q; Glade=%q", captureLine, observation, debug[0])
			}
			if !maps.Equal(got, want) {
				t.Fatalf("capture line %s: native=%q; Glade=%q", captureLine, want, got)
			}
		})
	}
}
