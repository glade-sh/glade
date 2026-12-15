package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestInvocableRequestRecordListNativeConformance(t *testing.T) {
	const marker = "GLADE_RL|"
	const fixture = "testdata/conformance/invocable_request_record_list"
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	apis := nativeAPIs50Through68()
	if len(rows) != len(apis)*4+1 || rows[0] != "api\troute\tprobe\tobservation" {
		t.Fatal("incomplete native record-list capture")
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		columns := strings.SplitN(row, "\t", 4)
		if len(columns) != 4 {
			t.Fatal("invalid native record-list observation")
		}
		api, route, probe := columns[0], columns[1], columns[2]
		key := api + "/" + route + "/" + probe
		if seen[key] || !slices.Contains(apis, api) || (route != "anonymous" && route != "istest") || (probe != "records" && probe != "defaults") {
			t.Fatalf("unexpected capture %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			prefix := "RL" + strings.TrimSuffix(api, ".0")
			entry := prefix + "Probe"
			suffixes := []string{"Wrapper", "Direct", "Probe", "ProbeTest"}
			if probe == "defaults" {
				entry = prefix + "Default"
				suffixes = []string{"Default", "DefaultTest"}
			}
			classes := map[string]string{}
			for _, suffix := range suffixes {
				source, err := os.ReadFile(filepath.Join(fixture, "RL62"+suffix+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				classes[prefix+suffix] = strings.ReplaceAll(string(source), "RL62", prefix)
			}
			index := nativeBoundaryIndex(t, api, classes, nil)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source accepted; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			var message string
			if route == "anonymous" {
				body := "System.assert(false,'" + marker + "'+" + entry + ".observe());"
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				_, execErr := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).execute(program)
				runtimeErr, ok := execErr.(*vm.RuntimeError)
				if !ok || !strings.HasSuffix(runtimeErr.Type, "AssertException") {
					t.Fatalf("missing native observation: %v", execErr)
				}
				message = runtimeErr.ExceptionMessage()
			} else {
				run := Run(index, Options{SelectedClasses: []string{entry + "Test"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("unexpected test selection: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
					t.Fatalf("missing native observation: %+v", problem)
				}
				message = problem.Message
			}
			_, payload, found := strings.Cut(message, marker)
			var got, want map[string]any
			if !found || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(columns[3]), &want) != nil {
				t.Fatalf("invalid native observation: %s", message)
			}
			if len(got) != len(want) || len(want) < 2 {
				t.Fatalf("unexpected row counts: Glade=%d native=%d", len(got), len(want))
			}
			for name, expected := range want {
				actual := got[name]
				if cell, ok := actual.(map[string]any); ok {
					delete(cell, "error")
				}
				if !reflect.DeepEqual(expected, actual) {
					t.Errorf("%s native=%v; Glade=%v", name, expected, actual)
				}
			}
		})
	}
}
