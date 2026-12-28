package apextest

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const (
	flowObserverFixture = "testdata/conformance/flow_observer"
	flowObserverHeader  = "fixture,api,route,class,method,exception,message"
)

func flowObserverPayload(exception, message, marker string) map[string]any {
	if exception != "System.AssertException" {
		return nil
	}
	payload, ok := strings.CutPrefix(message, "Assertion Failed: "+marker)
	var decoded map[string]any
	if !ok || json.Unmarshal([]byte(payload), &decoded) != nil {
		return nil
	}
	// The capture scrubber redacts even the public guide URL. Compare the
	// fault text, allowing only that specific scrubbed link as an equivalent.
	// This runs on native and Glade payloads alike on purpose, and it is an
	// exact-string rewrite, so it cannot loosen the comparison.
	const publicGuide = "<a href='https://developer.salesforce.com/docs/atlas.en-us.api.meta/api/sforce_api_calls_concepts_core_data_objects.htm#'>SOAP"
	for _, field := range []string{"faults", "published"} {
		values, _ := decoded[field].([]any)
		for i, value := range values {
			if message, ok := value.(string); ok {
				values[i] = strings.ReplaceAll(message, publicGuide, "<a href='<org-url>")
			}
		}
	}
	return decoded
}

func TestFlowObserverNativeConformance(t *testing.T) {
	inBothTiers(t, checkFlowObserverNativeConformance)
}

func checkFlowObserverNativeConformance(t *testing.T) {
	rows := readReleaseGateTSV(t, filepath.Join(flowObserverFixture, "org.tsv"), flowObserverHeader)
	cases := readReleaseGateTSV(t, filepath.Join(flowObserverFixture, "cases.tsv"), "cluster,probe,api,entry")
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			scope := map[string]bool{}
			probes := map[string]bool{}
			for _, row := range cases {
				if row[2] != api {
					continue
				}
				if scope[row[3]] || probes[row[1]] {
					t.Fatalf("duplicate named test or probe in scope: %v", row)
				}
				scope[row[3]] = true
				probes[row[1]] = true
			}
			if len(scope) != 137 {
				t.Fatalf("expected 137 scoped methods, found %d", len(scope))
			}
			for _, fixture := range []struct {
				name, source, grant string
				classes             []string
			}{
				{"extended", eventExtendedFixture, "EvtFixture", []string{"EvtProbeTest"}},
				{"faults", flowFaultFixture, "FltFixture", []string{"FltProbeTest"}},
				{"action", "testdata/conformance/flow_followups", "FlowCoreAOCaptureAccess", []string{"FollowupActionTest", "VersionProbe37cb37516bab"}},
			} {
				t.Run(fixture.name, func(t *testing.T) {
					want := map[string]map[string]any{}
					for _, row := range rows {
						if row[0] != fixture.name || row[1] != api {
							continue
						}
						class, method := row[3], row[4]
						entry := class + "." + method
						value := flowObserverPayload(row[5], row[6], flowObserverMarker(fixture.name, method))
						if row[2] != "istest" || value == nil || !scope[entry] {
							t.Fatalf("invalid, duplicate or out-of-scope native observation: %v", row)
						}
						delete(scope, entry)
						want[entry] = value
					}
					if len(want) == 0 {
						t.Fatal("missing native observations")
					}
					source := filepath.Join(fixture.source, "project")
					root := flowObserverProject(t, source, api)
					if fixture.name == "action" {
						body, err := os.ReadFile(filepath.Join(flowObserverFixture, "VersionProbe37cb37516bab.cls"))
						if err != nil {
							t.Fatal(err)
						}
						classes := filepath.Join(root, "force-app/main/default/classes")
						meta, err := os.ReadFile(filepath.Join(classes, "FollowupActionTest.cls-meta.xml"))
						if err != nil {
							t.Fatal(err)
						}
						writeFile(t, filepath.Join(classes, "VersionProbe37cb37516bab.cls"), string(body))
						writeFile(t, filepath.Join(classes, "VersionProbe37cb37516bab.cls-meta.xml"), string(meta))
					}
					writeCapturedAssignments(t, root, fixture.grant)
					index := loadTestIndex(t, root)
					opts := Options{SelectedClasses: fixture.classes, NoDiskCache: true, Parallelism: 1}
					discovered := Discover(index, opts)
					if len(discovered) != len(want) {
						t.Fatalf("discovered %d methods for %d native observations", len(discovered), len(want))
					}
					report := RunCasesContext(context.Background(), index, opts, discovered)
					for _, suite := range report.Suites {
						for _, result := range suite.Cases {
							entry := result.ClassName + "." + result.MethodName
							expected, found := want[entry]
							if !found {
								t.Fatalf("unexpected or duplicate test runner result: %s", entry)
							}
							delete(want, entry)
							t.Run(entry, func(t *testing.T) {
								if result.Status != testreport.StatusFail || result.Problem == nil {
									t.Fatalf("Flow observer did not reach its assertion: status=%s problem=%+v", result.Status, result.Problem)
								}
								marker := flowObserverMarker(fixture.name, result.MethodName)
								actual := flowObserverPayload(result.Problem.Type, result.Problem.Message, marker)
								if actual == nil {
									t.Fatalf("Flow observer did not reach %s: %s: %s", marker, result.Problem.Type, result.Problem.Message)
								}
								if !reflect.DeepEqual(actual, expected) {
									t.Fatalf("native=%v; Glade=%v", expected, actual)
								}
							})
						}
					}
					if len(want) != 0 {
						t.Fatalf("test runner omitted native observations: %v", want)
					}
				})
			}
			if len(scope) != 0 {
				t.Fatalf("missing native results for scoped methods: %v", scope)
			}
		})
	}
}

// TestFlowObserverWithheldGrantNativeConformance replays the denied controls:
// EvtProbeTest.PE08D_deliver run without the EvtFixture permission set.
//
// NATIVE observer read succeeds without grant testdata/conformance/flow_observer/org.tsv:185 istest 62.0
// NATIVE observer read throws QueryException testdata/conformance/flow_observer/org.tsv:323 istest 67.0
// NATIVE observer read throws QueryException testdata/conformance/flow_observer/org.tsv:459 istest 68.0
//
// At 67.0 and 68.0 the observer's bound SOQL for-loop runs in user mode, so the
// denied field surfaces as the bind error. See
// docs/soql-for-loop-bind-field-denial.md.
func TestFlowObserverWithheldGrantNativeConformance(t *testing.T) {
	const method = "PE08D_deliver"
	marker := flowObserverMarker("extended", method)
	rows := readReleaseGateTSV(t, filepath.Join(flowObserverFixture, "org.tsv"), flowObserverHeader)
	seen := map[string]bool{}
	for _, row := range rows {
		if row[0] != "denied" {
			continue
		}
		api := row[1]
		if row[2] != "istest" || row[3] != "EvtProbeTest" || row[4] != method || seen[api] {
			t.Fatalf("unexpected or duplicate denied control: %v", row)
		}
		seen[api] = true
		expected := flowObserverPayload(row[5], row[6], marker)
		if (expected == nil) != (row[5] == "System.QueryException") {
			t.Fatalf("denied control is neither an observation nor a query exception: %v", row)
		}
		t.Run(api, func(t *testing.T) {
			// No writeCapturedAssignments: the permission set stays withheld.
			root := flowObserverProject(t, filepath.Join(eventExtendedFixture, "project"), api)
			report := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"EvtProbeTest"},
				SelectedMethod:  method,
				NoDiskCache:     true,
				Parallelism:     1,
			})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result, got %+v", report.Summary())
			}
			result := report.Suites[0].Cases[0]
			if result.Status != testreport.StatusFail || result.Problem == nil {
				t.Fatalf("expected a failing result: status=%s problem=%+v", result.Status, result.Problem)
			}
			if result.Problem.Type != row[5] {
				t.Fatalf("native=%s: %s; Glade=%s: %s", row[5], row[6], result.Problem.Type, result.Problem.Message)
			}
			if expected == nil {
				if result.Problem.Message != row[6] {
					t.Fatalf("native=%s: %s; Glade=%s: %s", row[5], row[6], result.Problem.Type, result.Problem.Message)
				}
				return
			}
			actual := flowObserverPayload(result.Problem.Type, result.Problem.Message, marker)
			if !reflect.DeepEqual(actual, expected) {
				t.Fatalf("native=%v; Glade=%v", expected, actual)
			}
		})
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		if !seen[api] {
			t.Fatalf("missing native denied control at %s", api)
		}
	}
}

func flowObserverMarker(fixture, method string) string {
	if fixture == "action" {
		return "FF_ACTION|"
	}
	return "EVT_OBS|" + strings.Replace(method, "_", "|", 1) + "|"
}

func flowObserverProject(t *testing.T, source, api string) string {
	t.Helper()
	root := t.TempDir()
	if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		text := string(body)
		// Only the Apex version advances. The native Flow versions stay at 62.0.
		if rel == "sfdx-project.json" || strings.HasSuffix(rel, ".cls-meta.xml") {
			text = strings.ReplaceAll(text, "62.0", api)
		}
		writeFile(t, filepath.Join(root, rel), text)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return root
}
