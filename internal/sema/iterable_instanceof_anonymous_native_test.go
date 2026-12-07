package sema

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestIterableInstanceofAnonymousNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/iterable-instanceof-diagnostic"
	classSource, err := os.ReadFile(filepath.Join(dir, "ProbeTypes.cls"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	classPath := filepath.Join(root, "ProbeTypes.cls")
	writeSemaFile(t, classPath, string(classSource))
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("invalid row: %q", row)
		}
		if row[2] != "anonymous" {
			continue
		}
		id, api := row[0], row[1]
		key := id + "/" + api
		if seen[key] {
			t.Fatalf("duplicate %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			shape := strings.TrimSuffix(id, "-anonymous")
			src, err := os.ReadFile(filepath.Join(dir, shape+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			var want struct {
				Success bool   `json:"success"`
				Message string `json:"message"`
				Line    int    `json:"line"`
				Column  int    `json:"column"`
			}
			if err := json.Unmarshal([]byte(strings.ReplaceAll(row[3], `\"`, `"`)), &want); err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{classPath}}, schema.Schema{})
			result := AnalyzeAnonymous(index, string(src), api)
			if result.HasErrors() == want.Success {
				t.Fatalf("native success=%v diagnostics=%+v", want.Success, result.Diagnostics)
			}
			var errors []diagnostic.Diagnostic
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if len(errors) != 1 || errors[0].Message != want.Message || errors[0].NativeMessage != want.Message || errors[0].Range == nil || errors[0].Range.Start.Line != want.Line || errors[0].Range.Start.Column != want.Column {
				t.Fatalf("native=%+v diagnostics=%+v", want, result.Diagnostics)
			}
		})
	}
	if len(seen) != 9 {
		t.Fatalf("anonymous native rows=%d, want 9", len(seen))
	}
}
