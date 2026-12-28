package sema

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Each row compiles one commercepayments setter call in anonymous Apex.
func TestPaymentSetterCompileNative(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "payment_setter_compile")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	indexes := map[string]typesys.Index{}
	ran := 0
	for line, row := range rows[1:] {
		id, api, compiled, outcome := row[0], row[1], strings.EqualFold(row[3], "true"), row[5]
		source, err := os.ReadFile(filepath.Join(dir, "anon", id+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		index, ok := indexes[api]
		if !ok {
			index = typesys.Build(project.Project{Root: t.TempDir(), SourceAPIVersion: api}, schema.Schema{})
			indexes[api] = index
		}
		var errors []string
		for _, d := range AnalyzeAnonymous(index, string(source), api).Diagnostics {
			if d.Severity == diagnostic.Error {
				errors = append(errors, semaNativeDiagnosticText(d))
			}
		}
		ran++
		if compiled && len(errors) != 0 {
			t.Errorf("NATIVE %s %s org.tsv:%d compiles, got %q", id, api, line+2, errors)
		}
		if !compiled && (len(errors) == 0 || !strings.EqualFold(errors[0], outcome)) {
			t.Errorf("NATIVE %s %s org.tsv:%d: want %q, got %q", id, api, line+2, outcome, errors)
		}
	}
	if ran != 270 {
		t.Fatalf("replayed %d rows", ran)
	}
}
