package apextest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestAttachmentViewsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/content_child/neighbor_g5"
	seed := readFixtureFile(t, filepath.Join(fixture, "seed-views.apex"))
	report := readFixtureFile(t, filepath.Join(fixture, "report-views.apex"))
	metadata := map[string]string{}
	if err := fs.WalkDir(os.DirFS(filepath.Join(fixture, "metadata")), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		metadata[path] = readFixtureFile(t, filepath.Join(fixture, "metadata", path))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	oracles, err := filepath.Glob(filepath.Join(fixture, "G5-*", "org.tsv"))
	if err != nil || len(oracles) == 0 {
		t.Fatalf("attachment view native oracles: %v (error %v)", oracles, err)
	}
	for _, oracle := range oracles {
		id := filepath.Base(filepath.Dir(oracle))
		t.Run(id, func(t *testing.T) {
			body := seed + readFixtureFile(t, filepath.Join(filepath.Dir(oracle), "probe.apex"))
			if strings.Contains(body, "// @REPORT_VIEWS@") {
				body = strings.ReplaceAll(body, "// @REPORT_VIEWS@", report)
			} else {
				body += report
			}
			table := strings.Split(strings.TrimSpace(readFixtureFile(t, oracle)), "\n")
			if len(table) < 2 || table[0] != "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue" {
				t.Fatalf("invalid native oracle %s", oracle)
			}
			for _, line := range table[1:] {
				row := strings.Split(line, "\t")
				if len(row) != 9 || row[0] != id || row[3] != "true" {
					t.Fatalf("invalid native row %q", line)
				}
				api, route := row[1], row[2]
				t.Run(api+"/"+route, func(t *testing.T) {
					got := attachmentViewsObservations(t, api, route, body, metadata)
					var want []string
					for _, observation := range strings.Split(row[5], "; ") {
						want = append(want, "G5="+observation)
					}
					if strings.Join(got, "; ") != strings.Join(want, "; ") {
						t.Fatalf("Glade %q; native %q", got, want)
					}
				})
			}
		})
	}
}

func attachmentViewsObservations(t *testing.T, api, route, body string, metadata map[string]string) []string {
	t.Helper()
	const className = "JuniperProbeTest"
	var classes map[string]string
	if route == "istest" {
		body = strings.ReplaceAll(body, "System.debug('G5=", "observations.add('G5=")
		classes = map[string]string{className: "@IsTest private class " + className + " {\n" +
			"@IsTest static void probe() {\nList<String> observations = new List<String>();\n" +
			body + "\nAssert.fail(JSON.serialize(observations));\n}\n}\n"}
	}
	index := contentChildIndex(t, api, metadata, classes)
	org := capturedFixtureOrg(t, index, api)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
	switch route {
	case "anonymous":
		if analysis := sema.AnalyzeAnonymous(index, body, api); analysis.HasErrors() {
			t.Fatalf("anonymous semantics: %v", analysis.Diagnostics)
		}
		program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		result, err := runner.execute(program)
		if err != nil {
			t.Fatal(err)
		}
		return result.Debug
	case "istest":
		cases := Discover(index, Options{SelectedClasses: []string{className}, SelectedMethod: "probe"})
		if len(cases) != 1 {
			t.Fatalf("expected one named test, got %d", len(cases))
		}
		methods, compilationErrors := compileTestMethodsForIndex(&index, cases)
		invocations, invocationErrors := compileTestInvokePrograms(cases)
		key := testCaseKey(cases[0])
		if compilationErrors[key] != nil || invocationErrors[key] != nil {
			t.Fatalf("named compilation: %v %v", compilationErrors[key], invocationErrors[key])
		}
		machine := runner.newMachine()
		if err := machine.RegisterMethod(methods[key]); err != nil {
			t.Fatal(err)
		}
		machine.EnableTestContext()
		_, err := machine.ExecuteInClass(invocations[key], className)
		var assertion *vm.RuntimeError
		if !errors.As(err, &assertion) || contentChildExceptionType(assertion.Type) != "System.AssertException" {
			t.Fatalf("expected native observation assertion, got %v", err)
		}
		// Assert.fail prefixes its supplied message. Read the captured JSON
		// starting at the first marker instead of depending on that prefix.
		start := strings.Index(assertion.ExceptionMessage(), `["G5=`)
		if start < 0 {
			t.Fatalf("missing observation markers: %v", err)
		}
		var observations []string
		if err := json.Unmarshal([]byte(assertion.ExceptionMessage()[start:]), &observations); err != nil {
			t.Fatal(fmt.Errorf("decode observation assertion: %w", err))
		}
		return observations
	default:
		t.Fatalf("unknown attachment view route %q", route)
		return nil
	}
}
