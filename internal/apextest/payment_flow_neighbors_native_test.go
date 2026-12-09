package apextest

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestPaymentFlowNeighborsNativeConformance(t *testing.T) {
	dirs, err := filepath.Glob("testdata/conformance/payment_flow_shapes/neighbor-g4/G4-*")
	if err != nil || len(dirs) == 0 {
		t.Fatalf("missing native payment observations: %v", err)
	}
	for _, dir := range dirs {
		read := func(name string) string {
			t.Helper()
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			return string(data)
		}
		reader := csv.NewReader(strings.NewReader(read("org.tsv")))
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil || len(rows) < 2 {
			t.Fatalf("%s: missing observations: %v", dir, err)
		}
		for i, row := range rows[1:] {
			t.Run(row[0], func(t *testing.T) {
				t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", row[5], filepath.ToSlash(dir), i+2, row[2], row[1])
				id := strings.Split(row[0], "/")
				api, compiled, want := row[1], row[3] == "true", row[5]
				switch row[2] {
				case "anonymous":
					index := nativeBoundaryIndex(t, api, nil, nil)
					source := read(id[1] + ".apex")
					prepared := innerShapePrepareAnonymous(t, api, index, source)
					if !checkPaymentFlowCompilation(t, compiled, strings.TrimPrefix(want, "compile: "), prepared.diagnostics) {
						return
					}
					program, err := vm.CompileAnonymousWithOptions(prepared.body, vm.CompileOptions{
						APIVersion: api, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(prepared.merged, prepared.body, api),
					})
					if err != nil {
						t.Fatal(err)
					}
					org := orgFromIndex(index)
					org.APIVersion = api
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
					_, err = runner.execute(program)
					var runtimeErr *vm.RuntimeError
					if !errors.As(err, &runtimeErr) || "runtime: "+runtimeErr.TestExceptionType()+": "+runtimeErr.ExceptionMessage() != want {
						t.Errorf("Glade %v, native %s", err, want)
					}
				case "istest":
					class := "G4Pay" + strings.TrimPrefix(id[0], "G4-") + strings.ReplaceAll(id[1], "-", "") + id[3]
					index := nativeBoundaryIndex(t, api, map[string]string{class: read(class + ".cls")}, nil)
					if index.HasErrors() {
						t.Fatalf("invalid class: %v", index.Diagnostics)
					}
					if !checkPaymentFlowCompilation(t, compiled, strings.TrimPrefix(want, "compile: "), sema.Analyze(index).Diagnostics) {
						return
					}
					run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
						t.Fatalf("missing native assertion transport: %+v", run.Summary())
					}
					message := run.Suites[0].Cases[0].Problem.Message
					if _, got, found := strings.Cut(message, "G4:"); !found || got != want {
						t.Errorf("Glade %q, native %q", message, want)
					}
				default:
					t.Fatalf("unknown route %s", row[2])
				}
			})
		}
	}
}
