package apextest

import (
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestContentAssetIndependentSeedNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "content-asset-enabled-insert")
	f, err := os.Open(filepath.Join(dir, "org-independent.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatalf("native rows: %v %v", rows, err)
	}
	for _, row := range rows[1:] {
		row := row
		t.Run(row[0], func(t *testing.T) {
			if len(row) != 4 || row[1] != "68.0" || row[2] != "anonymous" {
				t.Fatalf("invalid row %v", row)
			}
			source, err := os.ReadFile(filepath.Join(dir, row[0]+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row[1]}, schema.Schema{})
			analysis := sema.AnalyzeAnonymous(index, string(source), row[1])
			var want map[string]any
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			if want["outcome"] == "compile-rejected" {
				message := ""
				for _, d := range analysis.Diagnostics {
					if d.Severity == diagnostic.Error {
						message = d.NativeMessage
						if message == "" {
							message = d.Message
						}
						break
					}
				}
				if message != want["value"] {
					t.Fatalf("native %v; Glade %q", want, message)
				}
				return
			}
			if analysis.HasErrors() {
				t.Fatalf("anonymous diagnostics: %v", analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			org.APIVersion = row[1]
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: row[1]})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			if err != nil || len(result.Debug) != 1 {
				t.Fatalf("execution: %v debug %v", err, result.Debug)
			}
			encoded, err := capturedObservationToken(result.Debug[0])
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err = json.Unmarshal(decoded, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native %v; Glade %v", want, got)
			}
		})
	}
}
