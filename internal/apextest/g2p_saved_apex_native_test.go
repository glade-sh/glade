package apextest

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestG2PSavedApexNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_saved_apex"
	const table = fixture + "/org.tsv"
	incident := regexp.MustCompile(`^Internal Salesforce Error: -?[0-9]+-[0-9]+ (\(-?[0-9]+\) \(-?[0-9]+\))$`)
	rows := readNativeTSV(t, table)
	if len(rows) != 19*16 {
		t.Fatalf("incomplete Salesforce capture: %d rows", len(rows))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, filepath.Join(fixture, "project"), root, api)
			index := loadTestIndex(t, root)
			observed := make(map[string]string)
			saved := Run(index, Options{SelectedClasses: []string{"V060ProbeTest"}, NoDiskCache: true, Parallelism: 1})
			if len(saved.Suites) != 1 || len(saved.Suites[0].Cases) != 13 {
				t.Fatalf("incomplete saved test results: %+v", saved.Summary())
			}
			for _, result := range saved.Suites[0].Cases {
				if result.Problem == nil {
					t.Fatalf("%s: missing fault or assertion transport", result.MethodName)
				}
				value := result.Problem.Message
				if result.Problem.Type == "System.AssertException" {
					var ok bool
					value, ok = strings.CutPrefix(value, "Assertion Failed: V060OBS|")
					if !ok {
						t.Fatalf("%s: unexpected assertion %q", result.MethodName, result.Problem.Message)
					}
				}
				observed["saved-test/"+result.MethodName] = value
			}
			program, err := vm.CompileAnonymousWithOptions(readSavedApexFixture(t, filepath.Join(fixture, "anonymous.apex")), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			anon, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
			if err != nil {
				t.Fatal(err)
			}
			if len(anon.Debug) != 3 {
				t.Fatalf("expected three anonymous observations, got %v", anon.Debug)
			}
			for _, msg := range anon.Debug {
				frame, ok := strings.CutPrefix(msg, "V060OBS|")
				name, observation, found := strings.Cut(frame, "|")
				if !ok || !found {
					t.Fatalf("invalid anonymous observation: %q", msg)
				}
				observed["anonymous/"+name] = observation
			}
			for i, row := range rows {
				if row["api"] != api {
					continue
				}
				key := row["route"] + "/" + row["case"]
				cite := fmt.Sprintf("NATIVE %s internal/apextest/%s:%d %s %s", row["case"], table, i+2, row["route"], api)
				t.Log(cite)
				got, found := observed[key]
				want := row["outcome"]
				// Salesforce assigns a new incident number to every failing invocation.
				// Both platform fingerprints and the message format must match.
				if nativeFault := incident.FindStringSubmatch(want); nativeFault != nil {
					localFault := incident.FindStringSubmatch(got)
					if localFault != nil && localFault[1] == nativeFault[1] {
						got = want
					}
				}
				if !found || got != want {
					t.Errorf("%s: Salesforce %q, Glade %q", cite, row["outcome"], got)
				}
				delete(observed, key)
			}
			if len(observed) != 0 {
				t.Fatalf("unmatched observations: %v", observed)
			}
		})
	}
}
