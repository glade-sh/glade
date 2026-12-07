package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Each source row records both routes for the entire version range. Expand it
// into separate calls using version-matched Flow metadata, Apex and endpoint.
func TestHistoricalFlowParentNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_flow_parent"
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")
	if len(rows) != 3 {
		t.Fatalf("expected two native rows, found %d", len(rows)-1)
	}
	for _, major := range []int{50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 68} {
		api := fmt.Sprintf("%d.0", major)
		for _, tc := range []struct {
			fixture string
			outcome string
			line    int
		}{
			{"account_name", "yes|no|no", 2},
			{"contact_account", "found|none|none", 3},
		} {
			t.Run(api+"/"+tc.fixture, func(t *testing.T) {
				fields := strings.Split(rows[tc.line-1], "\t")
				if len(fields) != 8 || fields[3] != "anonymous,istest" || fields[4] != "49.0-61.0,68.0" || !strings.Contains(fields[5], ": "+tc.outcome+" ") {
					t.Fatalf("native row %d changed: %q", tc.line, rows[tc.line-1])
				}
				runFlowParentObservation(t, api, filepath.Join(fixture, tc.fixture), fixture, tc.line, tc.outcome)
			})
		}
	}
}

func TestFlowParentReviewNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_flow_review"
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 3 {
		t.Fatalf("expected two native rows, found %d", len(rows)-1)
	}
	for _, tc := range []struct {
		id, project, native, outcome string
		line                         int
	}{
		{"28", fixture + "/contact_title", "Case after-create Contact.Title: match=yes; nonmatch=no; null title=no; null parent=no", "yes|no|no|no", 2},
		{"32", "testdata/conformance/g2p_flow_parent/contact_account", "18-character Contact source: found|none|none; native storage key representation is not observable", "found|none|none", 3},
	} {
		fields := strings.Split(rows[tc.line-1], "\t")
		if len(fields) != 7 || fields[0] != tc.id || fields[1] != "541" || fields[2] != "anonymous,istest" || fields[3] != "62.0-67.0" || fields[4] != tc.native {
			t.Fatalf("native row %d changed: %q", tc.line, rows[tc.line-1])
		}
		for major := 62; major <= 67; major++ {
			api := fmt.Sprintf("%d.0", major)
			t.Run(api+"/"+filepath.Base(tc.project), func(t *testing.T) {
				runFlowParentObservation(t, api, tc.project, fixture, tc.line, tc.outcome)
			})
		}
	}
}

func runFlowParentObservation(t *testing.T, api, project, evidence string, line int, outcome string) {
	t.Helper()
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(project, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	src := filepath.Join(root, "force-app/main/default")
	flow := read("Flow.xml")
	writeFile(t, filepath.Join(src, "flows/FlowProbe.flow-meta.xml"), strings.ReplaceAll(flow, "__API__", api))
	classMeta := fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api)
	for _, name := range []string{"FlowProbeCase", "FlowProbeTest"} {
		writeFile(t, filepath.Join(src, "classes", name+".cls-meta.xml"), classMeta)
	}
	writeFile(t, filepath.Join(src, "classes/FlowProbeCase.cls"), read("FlowProbeCase.cls"))
	const statement = "System.assert(false,'OBS|'+FlowProbeCase.run());"
	writeFile(t, filepath.Join(src, "classes/FlowProbeTest.cls"), "@IsTest private class FlowProbeTest { @IsTest static void probe() { "+statement+" } }")
	index := loadTestIndex(t, root)
	for _, route := range []string{"anonymous", "istest"} {
		t.Run(route, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", outcome, evidence, line, route, api)
			t.Log(citation)
			var kind, message string
			if route == "anonymous" {
				org := capturedFixtureOrg(t, index, api)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				program, err := vm.CompileAnonymousWithOptions(statement, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatalf("%s: %v", citation, err)
				}
				_, err = runner.newMachine().Execute(program)
				var runtimeErr *vm.RuntimeError
				if !errors.As(err, &runtimeErr) {
					t.Fatalf("%s: expected observation, got %v", citation, err)
				}
				kind, message = runtimeErr.Type, runtimeErr.ExceptionMessage()
			} else {
				run := Run(index, Options{SelectedClasses: []string{"FlowProbeTest"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if run.Summary().Total != 1 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("%s: missing observation, got %+v", citation, run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				kind, message = problem.Type, problem.Message
			}
			_, got, ok := strings.Cut(message, "OBS|")
			if flowRefsExceptionType(kind) != "System.AssertException" || !ok || got != outcome {
				t.Fatalf("%s: Glade returned %s %s", citation, kind, message)
			}
		})
	}
}
