package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestEmailResultJSONNativeConformance(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "json", "messaging_results", "g1-38")
	for _, api := range []string{"61.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			rows := emailObservationRows(t, fixture, api)
			root := t.TempDir()
			writeEmailObservationProject(t, root, api)
			for _, row := range rows {
				switch row.route {
				case "anonymous":
				case "named":
					classes := installEmailObservationClasses(t, root, api, filepath.Join(fixture, row.shape))
					if len(classes) != 1 {
						t.Fatalf("expected one native named helper for %s, got %v", row.shape, classes)
					}
				default:
					t.Fatalf("unexpected native observation route %s", row.route)
				}
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("helper compilation: parser=%v semantics=%v", index.Diagnostics, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			for _, row := range rows {
				t.Run(row.shape, func(t *testing.T) {
					source, err := os.ReadFile(filepath.Join(fixture, row.shape, "observe.apex"))
					if err != nil {
						t.Fatal(err)
					}
					analysis := sema.AnalyzeAnonymous(index, string(source), api)
					program, compileErr := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
					if analysis.HasErrors() || compileErr != nil {
						t.Fatalf("observation compilation: error=%v diagnostics=%v", compileErr, analysis.Diagnostics)
					}
					_, err = runner.execute(program)
					var runtimeErr *vm.RuntimeError
					if !errors.As(err, &runtimeErr) || !strings.HasSuffix(runtimeErr.Type, "AssertException") {
						t.Fatalf("expected observation assertion, got %v", err)
					}
					// Native reports the same two getters in either order.
					for i, want := range row.want {
						row.want[i] = orderedEmailResultGetterConflict(want)
					}
					assertEmailObservation(t, row, orderedEmailResultGetterConflict(runtimeErr.ExceptionMessage()))
				})
			}
		})
	}
}

func orderedEmailResultGetterConflict(message string) string {
	const getter = "common.api.soap.wsdl.SendEmailResult#getSuccess(0 params)"
	const predicate = "common.api.soap.wsdl.SendEmailResult#isSuccess(0 params)"
	return strings.ReplaceAll(message, predicate+" vs "+getter, getter+" vs "+predicate)
}
