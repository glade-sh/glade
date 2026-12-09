package apextest

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type changeEventGridObservation struct {
	Count  int      `json:"count"`
	Own    []string `json:"own"`
	First  string   `json:"first"`
	Last   string   `json:"last"`
	SHA256 string   `json:"sha256"`
}

// The capture columns identify source-bound native test rows at a13a222a28fd.
// The full debug inventory and the compact assertion have matching digests
// at every captured source API for a plain Developer scratch definition.
func TestChangeEventGridNativeConformance(t *testing.T) {
	testChangeEventGridAPIs(t, false)
}

func TestChangeEventGridNativeConformanceFromAPI60(t *testing.T) {
	testChangeEventGridAPIs(t, true)
}

func testChangeEventGridAPIs(t *testing.T, fromAPI60 bool) {
	const fixture = "testdata/conformance/change_event_grid"
	const project = "testdata/conformance/global_describe_changeevent_full/project"
	const debugClass = "VersionProbe0fde8cd887a8"
	source, err := os.ReadFile(filepath.Join(fixture, debugClass+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 || !slices.Equal(rows[0], []string{"source_api", "debug_capture", "assertion_capture", "observation"}) {
		t.Fatalf("invalid native observations: %v", err)
	}
	for i, row := range rows[1:] {
		api, debugCapture, assertionCapture, observation := row[0], row[1], row[2], row[3]
		major := 50 + i
		if api != fmt.Sprintf("%d.0", major) {
			t.Fatalf("unexpected native source API %q", api)
		}
		if (major >= 60) != fromAPI60 {
			continue
		}
		t.Run(api, func(t *testing.T) {
			var want changeEventGridObservation
			if err := json.Unmarshal([]byte(observation), &want); err != nil || want.Count == 0 || want.SHA256 == "" {
				t.Fatalf("invalid native observation %q: %v", observation, err)
			}
			root := copyNativeBehaviorProject(t, project, api)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName":"Version Oracle","edition":"Developer"}`)
			t.Run("assertion", func(t *testing.T) {
				run := Run(loadTestIndex(t, root), Options{
					SelectedClasses: []string{"ChangeEventFullProbeTest"}, SelectedMethod: "observe", Parallelism: 1, NoDiskCache: true,
				})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one observation: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
					t.Fatalf("missing assertion observation: %+v", problem)
				}
				var got changeEventGridObservation
				_, payload, ok := strings.Cut(problem.Message, "OBS|")
				if !ok || json.Unmarshal([]byte(payload), &got) != nil {
					t.Fatalf("missing assertion payload: %q", problem.Message)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s native=%+v; Glade=%+v", assertionCapture, want, got)
				}
			})
			t.Run("debug", func(t *testing.T) {
				path := filepath.Join(root, "force-app/main/default/classes", debugClass+".cls")
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				var debug []string
				run := Run(loadTestIndex(t, root), Options{
					SelectedClasses: []string{debugClass}, SelectedMethod: "probe", Parallelism: 1, NoDiskCache: true,
					debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
				})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("saved Apex test failed: %+v", run.Suites)
				}
				if len(debug) != 1 || !strings.HasPrefix(debug[0], "OBS|") {
					t.Fatalf("missing Apex observation: %q", debug)
				}
				var full struct {
					Count int      `json:"count"`
					Keys  []string `json:"keys"`
					Own   []string `json:"own"`
				}
				if err := json.Unmarshal([]byte(strings.TrimPrefix(debug[0], "OBS|")), &full); err != nil || full.Count == 0 || full.Count != len(full.Keys) {
					t.Fatalf("invalid debug inventory: Count=%d Keys=%d, %v", full.Count, len(full.Keys), err)
				}
				got := changeEventGridObservation{
					Count: full.Count, Own: full.Own, First: full.Keys[0], Last: full.Keys[len(full.Keys)-1],
					SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(full.Keys, ",")))),
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s native=%+v; Glade=%+v", debugCapture, want, got)
				}
			})
		})
	}
}
