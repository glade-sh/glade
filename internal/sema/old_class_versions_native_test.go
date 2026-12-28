package sema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Every row compiles one class as Salesforce does at its saved version, and
// reports the native problem of a refused one. See
// testdata/old_class_versions/RUN-FACTS.txt.
func TestOldClassVersionsNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "old_class_versions")
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join(dir, "classes", "*.cls"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:]
	if len(rows) != len(paths) || len(rows) < 100 {
		t.Fatalf("%d rows for %d classes", len(rows), len(paths))
	}
	result := Analyze(typesys.Build(project.Project{Root: dir, SourceAPIVersion: "62.0", ApexFiles: paths}, schema.Schema{}))
	problems := map[string][]string{}
	for _, d := range result.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(d.File), ".cls")
		problems[name] = append(problems[name], semaNativeDiagnosticText(d))
	}
	for _, row := range rows {
		cells := strings.Split(row, "\t")
		name, api, compiled, native := cells[0], cells[1], cells[2] == "true", cells[3]
		got := problems[name]
		switch {
		case compiled && len(got) != 0:
			t.Errorf("%s %s compiles in Salesforce, got %q", name, api, got)
		case !compiled && (len(got) == 0 || got[0] != native):
			t.Errorf("%s %s: want %q, got %q", name, api, native, got)
		}
	}
}
