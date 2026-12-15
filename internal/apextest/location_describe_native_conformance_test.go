package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// location_describe/org.tsv:2-134 contains the original controls. Rows 135-666
// repeat the anonymous observer and saved method before and after assigning
// ProbeAccess at every API from 50.0 through 68.0.
func TestLocationDescribeNativeProject(t *testing.T) {
	const dir = "testdata/conformance/location_describe"
	type observations struct {
		debug []string
		saved int
	}
	samples := map[[3]string]observations{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		assignment := row["assignment"]
		if assignment == "unrecorded" && row["run"] == "original" {
			// These older rows match the controlled unassigned replay (RUN-FACTS.txt).
			assignment = "unassigned"
		}
		key := [3]string{row["api"], assignment, row["run"]}
		sample := samples[key]
		switch row["route"] {
		case "anonymous":
			sample.debug = append(sample.debug, strings.Join([]string{"CAPTURE", row["case"], row["contains"], row["name"], row["compound"]}, "|"))
		case "istest":
			if row["case"] != "all assertions" || row["contains"] != "pass" || row["name"] != "-" || row["compound"] != "-" {
				t.Fatalf("unexpected native saved result %v", row)
			}
			sample.saved++
		default:
			t.Fatalf("unexpected native route %q", row["route"])
		}
		samples[key] = sample
	}
	if len(samples) != 19*5 {
		t.Fatalf("got %d native samples, want one prior and four repeated controls per API", len(samples))
	}
	for key, sample := range samples {
		if len(sample.debug) != 6 || sample.saved != 1 {
			t.Fatalf("%v has %d anonymous observations and %d saved tests", key, len(sample.debug), sample.saved)
		}
	}
	source := readFixtureFile(t, filepath.Join(dir, "anonymous.apex"))
	for _, api := range nativeAPIs50Through68() {
		_, priorAssigned := samples[[3]string{api, "assigned", "original"}]
		_, priorUnassigned := samples[[3]string{api, "unassigned", "original"}]
		if priorAssigned == priorUnassigned {
			t.Fatalf("expected one original control at API %s", api)
		}
		for _, grant := range []string{"unassigned", "assigned"} {
			t.Run(api+"/"+grant, func(t *testing.T) {
				fixture := newRouteRowsFixture(t, dir, api, func(root string) {
					writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
					if grant == "assigned" {
						writeCapturedAssignments(t, root, "ProbeAccess")
					}
				})
				// The copied project pins LocationProbe67 to the current API.
				class := "LocationProbe67"
				if api == "62.0" {
					class = "LocationProbe62"
				}
				opts := Options{SelectedClasses: []string{class}, SelectedMethod: "capture", NoDiskCache: true, Parallelism: 1, PerfCounters: true}
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := fixture.machine()
				machine.SetSOAPExecuteAnonymous(true)
				machine.SetAssumeDeployedPermissionSets(true) // glade exec
				for _, pass := range []string{"1", "2"} {
					sample, ok := samples[[3]string{api, grant, pass}]
					if !ok {
						t.Fatalf("missing native pass %s", pass)
					}
					result, err := machine.Execute(program)
					if err != nil || !slices.Equal(result.Debug, sample.debug) {
						t.Errorf("pass %s anonymous: %v\nGlade %v\nnative %v", pass, err, result.Debug, sample.debug)
					}
					if prior, ok := samples[[3]string{api, grant, "original"}]; ok && !slices.Equal(result.Debug, prior.debug) {
						t.Errorf("prior anonymous observations: Glade %v, native %v", result.Debug, prior.debug)
					}
					ResetPerfCounters()
					run := Run(fixture.index, opts)
					if pass == "2" {
						if phases := SnapshotPerfCounters().Phases; phases.MemoryCacheHits != 1 || phases.CacheMisses != 0 {
							t.Fatalf("warm project cache: %+v", phases)
						}
					}
					if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 || summary.Failed != 0 || summary.Errors != 0 {
						for _, suite := range run.Suites {
							for _, c := range suite.Cases {
								if c.Problem != nil {
									t.Logf("%s: %+v", c.MethodName, *c.Problem)
								}
							}
						}
						t.Fatalf("pass %s saved: %+v", pass, summary)
					}
				}
				if grant == "unassigned" {
					assignCapturedPermissionSets(t, machine.Org, "ProbeAccess")
					result, err := machine.Execute(program)
					assigned := samples[[3]string{api, "assigned", "1"}]
					if err != nil || !slices.Equal(result.Debug, assigned.debug) {
						t.Fatalf("after assignment: %v, Glade %v, native %v", err, result.Debug, assigned.debug)
					}
				}
			})
		}
	}
}
