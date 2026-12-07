package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestUserModeInsertGridNativeConformance(t *testing.T) {
	const conformance = "testdata/conformance"
	const class = "VersionProbeb691cf051dc3"
	dir := filepath.Join(conformance, "user_mode_insert_grid")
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
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 20 || !slices.Equal(rows[0], []string{"source_api", "observation"}) {
		t.Fatal("incomplete native matrix")
	}
	for i, row := range rows[1:] {
		api, native := row[0], row[1]
		if api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("unexpected native API %s", api)
		}
		t.Run(api, func(t *testing.T) {
			// Reuse the metadata shipped with the original insert/event probe.
			root := copyNativeBehaviorProject(t, filepath.Join(conformance, "insert_event_child", "project"), api)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName":"Version Oracle","edition":"Developer"}`)
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			var debug []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("saved Apex test failed: %+v", run.Suites)
			}
			if len(debug) != 1 {
				t.Fatalf("expected one observation, got %q", debug)
			}
			payload, ok := strings.CutPrefix(debug[0], "OBS|")
			var got, want any
			if !ok || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(native), &want) != nil {
				t.Fatalf("invalid observation: native=%q; Glade=%q", native, debug[0])
			}
			compareObservedMap(t, got, want)
		})
	}
}
