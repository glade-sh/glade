package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestAbstractRedeclarationVersionNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/abstract-override-redeclaration-version"
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	const expectedRows = 2 * 19
	if len(records)-1 != expectedRows {
		t.Fatalf("expected %d native rows, got %d", expectedRows, len(records)-1)
	}
	for _, row := range records[1:] {
		row := row
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			if row[2] != "anonymous" {
				t.Fatal(row[2])
			}
			var want struct {
				Compiled      bool   `json:"compiled"`
				Exception     string `json:"exception"`
				ExceptionType string `json:"exception_type"`
			}
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(dir, row[0], "anonymous.apex"))
			if err != nil {
				t.Fatal(err)
			}
			source := string(raw)
			classes := nativeBoundaryAnonymousDeclarations(t, source)
			body := []byte(source)
			for _, decl := range apexast.ParseSource("anonymous.cls", source).Declarations {
				if decl.Kind == apexast.DeclarationClass || decl.Kind == apexast.DeclarationInterface || decl.Kind == apexast.DeclarationEnum {
					for i := decl.Range.Start.Offset; i < decl.Range.End.Offset; i++ {
						if body[i] != '\n' && body[i] != '\r' {
							body[i] = ' '
						}
					}
				}
			}
			index := sema.WithAnonymousDeclarationContext(nativeBoundaryIndex(t, row[1], classes, nil))
			diagnostics := sema.NativeLifecycleDiagnostics(index, index.Diagnostics)
			if !nativeObservationHasErrors(diagnostics) {
				diagnostics = append(diagnostics, sema.AnalyzeAnonymousDeclarations(index).Diagnostics...)
			}
			if !nativeObservationHasErrors(diagnostics) {
				diagnostics = append(diagnostics, sema.AnalyzeAnonymous(index, string(body), row[1]).Diagnostics...)
			}
			if !want.Compiled || nativeObservationHasErrors(diagnostics) {
				t.Fatalf("native compiled=%v; diagnostics=%v", want.Compiled, diagnostics)
			}
			runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
			if err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: row[1], ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(index, string(body), row[1])})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = row[1]
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			_, err = runner.execute(program)
			var runtimeErr *vm.RuntimeError
			if !errors.As(err, &runtimeErr) || !strings.EqualFold(runtimeErr.Type, want.ExceptionType) || runtimeErr.ExceptionMessage() != want.Exception {
				t.Fatalf("native %s: %s; local %v", want.ExceptionType, want.Exception, err)
			}
		})
	}
}
