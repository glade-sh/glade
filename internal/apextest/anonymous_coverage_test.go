package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestAnonymousDependentClassNativeDiagnostic(t *testing.T) {
	const fixture = "testdata/conformance/compile_diagnostics/neighbor_r3g3/transitive"
	capture, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { capture.Close() })
	reader := csv.NewReader(capture)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 {
		t.Fatalf("read transitive Salesforce capture: %d rows, %v", len(rows), err)
	}
	source, err := os.ReadFile(filepath.Join(fixture, "transitive.anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}

	for _, row := range rows[1:] {
		t.Run(row[1], func(t *testing.T) {
			root := t.TempDir()
			var files []string
			for _, name := range []string{"NeighborG3Root", "NeighborG3Mid", "NeighborG3Top"} {
				filename := name + ".cls"
				body, err := os.ReadFile(filepath.Join(fixture, filename))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, filename)
				writeFile(t, path, string(body))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion></ApexClass>")
				files = append(files, path)
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row[1], ApexFiles: files}, schema.Schema{})
			if index.HasErrors() {
				t.Fatalf("index project: %v", index.Diagnostics)
			}
			problem := CheckAnonymousDependentClass(index, string(source), nil)
			if problem == nil || problem.Range == nil {
				t.Fatalf("expected positioned dependent class error %q, got %v", row[5], problem)
			}
			position := problem.Range.Start
			got := fmt.Sprintf("compile %d:%d %s", position.Line, position.Column, strings.Join(strings.Fields(problem.Message), " "))
			if got != row[5] {
				t.Fatalf("got %q, Salesforce returned %q", got, row[5])
			}

			// Referencing the valid class directly must not pull in its invalid callers.
			const valid = "Integer observed = NeighborG3Root.value(7);"
			if problem := CheckAnonymousDependentClass(index, valid, nil); problem != nil {
				t.Errorf("valid saved class reported as invalid: %v", problem)
			}
			if err := CheckAnonymousProjectReferences(index, valid, nil); err != nil {
				t.Errorf("valid saved class failed reference validation: %v", err)
			}
		})
	}
}

func TestPrepareToolingRejectsMalformedAnonymousTypesNative(t *testing.T) {
	const fixture = "../server/testdata/conformance/anonymous_declarations"
	capture, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { capture.Close() })
	reader := csv.NewReader(capture)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	const expectedRows = 1 + (68-50+1)*2*3 // Header, APIs, routes, and invalid declarations.
	if err != nil || len(rows) != expectedRows {
		t.Fatalf("read anonymous type Salesforce capture: %d rows, %v", len(rows), err)
	}

	for _, kind := range []string{"class", "interface", "enum"} {
		t.Run(kind, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(fixture, "26-invalid-"+kind+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			const api = "67.0"
			id := "neighbor_g2_26_26_invalid_" + kind + "_tooling_rest_67_0"
			var want string
			for _, row := range rows[1:] {
				if row[0] == id && row[1] == api && row[3] == "false" && row[4] == "false" {
					want = strings.TrimPrefix(row[5], "compile error: ")
					break
				}
			}
			if want == "" {
				t.Fatalf("missing Salesforce rejection for %s", id)
			}
			index := typesys.Index{Project: typesys.ProjectInfo{SourceAPIVersion: api}}
			prepared, err := PrepareToolingAnonymousSource(string(source), index)
			t.Cleanup(prepared.Close)
			var problem *AnonymousDeclarationCompileError
			if !errors.As(err, &problem) || problem.Error() != want {
				t.Fatalf("got %v, Salesforce returned %q", err, want)
			}
		})
	}
}
