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

func TestQueryWithBindsNeighborNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/query-with-binds-overload-diagnostic"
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
		if !strings.HasPrefix(row[0], "neighbor-") {
			continue
		}
		key := strings.Join(row[:3], "/")
		if seen[key] {
			t.Fatalf("duplicate: %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			ext := ".cls"
			if row[2] == "anonymous" {
				ext = ".apex"
			}
			src, err := os.ReadFile(filepath.Join(dir, row[0]+ext))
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
			var result Result
			if row[2] == "anonymous" {
				root := t.TempDir()
				idx := typesys.Build(project.Project{Root: root, SourceAPIVersion: row[1]}, schema.Schema{})
				result = AnalyzeAnonymous(idx, string(src), row[1])
			} else {
				result = analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"QwbNeighbor.cls": string(src)}, row[1])
			}
			var errors []diagnostic.Diagnostic
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if want.Success || len(errors) != 1 || errors[0].Message != want.Message || errors[0].Range == nil || errors[0].Range.Start.Line != want.Line || errors[0].Range.Start.Column != want.Column {
				t.Fatalf("native=%+v diagnostics=%+v", want, result.Diagnostics)
			}
		})
	}
	if len(seen) != 8 {
		t.Fatalf("native neighbor rows=%d, want 8", len(seen))
	}
}
