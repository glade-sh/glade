package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

type flowOffsetAtomicObservation struct {
	DeploySuccess         bool     `json:"deploy_success"`
	DeployStatus          string   `json:"deploy_status"`
	DeployedComponents    []string `json:"deployed_components"`
	FlowPresent           bool     `json:"flow_present"`
	Rejected              []string `json:"rejected"`
	Test                  string   `json:"test"`
	UnrelatedClassPresent bool     `json:"unrelated_class_present"`
	UnrelatedTestPresent  bool     `json:"unrelated_test_present"`
}

// An Apex action carrying <offset> in a Flow saved at API 63.0, deployed under
// sourceApiVersion 60.0, is rejected, and the rejection fails the whole
// deployment: the unrelated class and its test never land and no test can run.
// NATIVE Flow offset rejected, whole deploy fails, test not run
// internal/apextest/testdata/conformance/flow_action_offset_manifest_atomic/org.tsv:2 deploy-then-test 60.0
// NATIVE Flow offset accepted, unrelated test passes
// internal/apextest/testdata/conformance/flow_action_offset_manifest_atomic/org.tsv:3-4 deploy-then-test 62.0 67.0
// NATIVE no Flow at 60.0, deploy succeeds, unrelated test passes
// internal/apextest/testdata/conformance/flow_action_offset_manifest_atomic/org.tsv:5 deploy-then-test 60.0
func TestFlowActionOffsetManifestAtomicNative(t *testing.T) {
	const fixture = "testdata/conformance/flow_action_offset_manifest_atomic"
	readRows := func(name string) [][]string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		var rows [][]string
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
			rows = append(rows, strings.Split(line, "\t"))
		}
		return rows
	}
	native := map[string]flowOffsetAtomicObservation{}
	for _, cells := range readRows("org.tsv") {
		if len(cells) != 4 || cells[1] != "deploy-then-test" {
			t.Fatalf("bad native row %q", cells)
		}
		var obs flowOffsetAtomicObservation
		if err := json.Unmarshal([]byte(cells[3]), &obs); err != nil {
			t.Fatal(err)
		}
		native[cells[2]] = obs
	}
	cases := readRows("cases.tsv")
	if len(cases) != 4 || len(native) != 4 {
		t.Fatalf("expected 4 cases and 4 native rows, got %d and %d", len(cases), len(native))
	}
	readProject := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(fixture, "project", rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	const base = "force-app/main/default/"
	for _, c := range cases {
		id, api, withFlow := c[0], c[1], c[2] == "1"
		t.Run(id+"/"+api, func(t *testing.T) {
			obs, ok := native[id]
			if !ok {
				t.Fatalf("no native row for case %s", id)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), strings.ReplaceAll(readProject("sfdx-project.json"), "60.0", api))
			for _, name := range []string{"FlowOffsetAction", "UnrelatedThing", "UnrelatedThingTest"} {
				writeFile(t, filepath.Join(root, base, "classes", name+".cls"), readProject(base+"classes/"+name+".cls"))
				writeFile(t, filepath.Join(root, base, "classes", name+".cls-meta.xml"), strings.ReplaceAll(readProject(base+"classes/"+name+".cls-meta.xml"), "60.0", api))
			}
			const flowFile = base + "flows/OffsetFlow.flow-meta.xml"
			if withFlow {
				writeFile(t, filepath.Join(root, flowFile), readProject(flowFile))
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			rejections := project.FlowVersionRejectionsFromShapes(p, project.FlowVersionShapes(p, nil))

			if !obs.DeploySuccess {
				// Native: the rejection fails the whole deployment.
				if withFlow != (len(obs.Rejected) == 1) || obs.DeployStatus != "Failed" ||
					obs.UnrelatedClassPresent || obs.UnrelatedTestPresent || obs.FlowPresent ||
					!strings.HasPrefix(obs.Test, "not run") {
					t.Fatalf("native row is not a whole-project failure: %+v", obs)
				}
				want := "Property 'offset' not valid in version " + api
				if len(rejections) != 1 || rejections[0].Code != "GLADEFLOWPROPERTY001" || rejections[0].Message != want {
					t.Fatalf("native rejects the project at %s; rejections = %+v, want %q", api, rejections, want)
				}
				// No test from the rejected project may run: the project index
				// carries the deployment error, so the caller must stop before
				// selecting any test.
				index := loadTestIndex(t, root)
				found := false
				for _, d := range index.Diagnostics {
					if d.Code == "GLADEFLOWPROPERTY001" && d.Message == want {
						found = true
					}
				}
				if !found {
					t.Fatalf("project index lacks the deployment error %q: %+v", want, index.Diagnostics)
				}
				return
			}
			if len(rejections) != 0 {
				t.Fatalf("native deploys at %s, got %+v", api, rejections)
			}
			if !obs.UnrelatedClassPresent || !obs.UnrelatedTestPresent || obs.FlowPresent != withFlow ||
				obs.Test != "outcome=Passed ran=1 passing=1 failing=0" {
				t.Fatalf("native accept row is inconsistent: %+v", obs)
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"UnrelatedThingTest"}, NoDiskCache: true, Parallelism: 1})
			if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
				t.Fatalf("unrelated test result %+v, native %q: %s", s, obs.Test, fmt.Sprint(firstRunProblem(run)))
			}
		})
	}
}
