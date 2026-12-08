package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestWorkOrderLineProductMutationNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g2p_work_order_line_product"
	const probe = "LineProductProbe"
	const testClass = "LineProductTest"
	type observation struct {
		line   int
		values []string
	}
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if lines[0] != "case\tapi\troute\tobserved" {
		t.Fatal("unexpected capture columns")
	}
	rows := map[[2]string]map[string][]observation{}
	for n, line := range lines[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			t.Fatalf("invalid capture line %d", n+2)
		}
		row := observation{line: n + 2}
		if err := json.Unmarshal([]byte(cols[3]), &row.values); err != nil {
			t.Fatal(err)
		}
		key := [2]string{cols[1], cols[2]}
		if rows[key] == nil {
			rows[key] = map[string][]observation{}
		}
		name := cols[0]
		rows[key][name] = append(rows[key][name], row)
	}
	if len(rows) != 2*19 {
		t.Fatalf("expected two routes at each of nineteen API versions, got %d groups", len(rows))
	}
	sources := map[string]string{}
	for _, name := range []string{probe, testClass} {
		sources[name] = readSavedApexFixture(t, filepath.Join(fixture, name+".cls"))
	}
	anonymous := readSavedApexFixture(t, filepath.Join(fixture, "anonymous.apex"))
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, sources, nil, nil,
				nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer","features":["FieldService:1"]}`})
			for _, route := range []string{"anonymous", "istest"} {
				t.Run(route, func(t *testing.T) {
					observed := rows[[2]string{api, route}]
					if len(observed) != 9 {
						t.Fatalf("expected nine capture cases, got %d", len(observed))
					}
					var message string
					if route == "anonymous" {
						analysis := sema.AnalyzeAnonymous(index, anonymous, api)
						program, err := vm.CompileAnonymousWithOptions(anonymous, vm.CompileOptions{APIVersion: api})
						if analysis.HasErrors() || err != nil {
							t.Fatalf("anonymous compile: %v %v", analysis.Diagnostics, err)
						}
						org := orgFromIndex(index)
						org.APIVersion = api
						runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
						_, err = runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
						message = anonymousAssertionMessage(t, err)
					} else {
						run := Run(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: "compareRows", NoDiskCache: true, Parallelism: 1})
						if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
							t.Fatalf("test runner: %+v", run.Summary())
						}
						problem := run.Suites[0].Cases[0].Problem
						if problem == nil || problem.Type != "System.AssertException" {
							t.Fatalf("missing observations: %+v", problem)
						}
						message = problem.Message
					}
					_, raw, found := strings.Cut(message, "CAPTURE|")
					var got map[string][]string
					if !found || json.Unmarshal([]byte(raw), &got) != nil {
						t.Fatalf("missing observation map: %s", message)
					}
					if len(got) != len(observed) {
						t.Errorf("got %d cases for %d native cases", len(got), len(observed))
					}
					for name, captures := range observed {
						if len(captures) != 3 {
							t.Fatalf("%s: expected original capture and two repeats, got %d observations", name, len(captures))
						}
						for _, row := range captures {
							citation := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", name, fixture, row.line, route, api)
							if !slices.Equal(got[name], row.values) {
								t.Errorf("%s\nGlade %q\nnative %q", citation, got[name], row.values)
							}
						}
						delete(got, name)
					}
					if len(got) != 0 {
						t.Errorf("observations with no native row: %v", got)
					}
				})
			}
		})
	}
}
