package sema

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestDependentSObjectArgumentNativeCompile(t *testing.T) {
	dir, err := filepath.Abs("testdata/dependent_sobject_argument")
	if err != nil {
		t.Fatal(err)
	}
	cases := reviewedCompilerTSV(t, filepath.Join(dir, "cases.tsv"), 5)
	rows := reviewedCompilerTSV(t, filepath.Join(dir, "org.tsv"), 7)
	if len(cases) != 18 || len(rows) != len(cases) {
		t.Fatalf("expected six cases at three APIs, got %d cases and %d native results", len(cases), len(rows))
	}
	sources := make(map[string][]string)
	for _, c := range cases {
		if c[2] != "named-class" {
			t.Fatalf("unexpected route: %v", c)
		}
		sources[c[0]+"/"+c[1]] = []string{filepath.Join(dir, c[3]), filepath.Join(dir, c[4])}
	}
	for _, row := range rows {
		name := row[0] + "/" + row[1]
		files, ok := sources[name]
		if !ok {
			t.Fatalf("duplicate or unmapped native row: %s", name)
		}
		delete(sources, name)
		t.Run(name, func(t *testing.T) {
			index := typesys.Build(project.Project{Root: dir, SourceAPIVersion: row[0], ApexFiles: files}, schema.Schema{})
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			result := Analyze(index)
			compiled, err := strconv.ParseBool(row[2])
			if err != nil || compiled != !result.HasErrors() {
				t.Fatalf("native compiled=%s, Glade diagnostics=%+v", row[2], result.Diagnostics)
			}
			if compiled {
				return
			}
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected one diagnostic, got %+v", result.Diagnostics)
			}
			d := result.Diagnostics[0]
			variable, ok := strings.CutPrefix(row[6], "Variable does not exist: ")
			if !ok || d.Code != "GLADESEMA013" || d.Severity != diagnostic.Error || !strings.Contains(d.Message, strconv.Quote(variable)) {
				t.Fatalf("native %q, Glade %+v", row[6], d)
			}
			if d.NativeMessage != row[6] {
				t.Fatalf("native diagnostic %q, Glade native diagnostic %q", row[6], d.NativeMessage)
			}
			if filepath.Base(d.File) != row[3]+".cls" || d.Range == nil || strconv.Itoa(d.Range.Start.Line) != row[4] || strconv.Itoa(d.Range.Start.Column) != row[5] {
				t.Fatalf("native %s.cls at %s:%s, Glade %+v", row[3], row[4], row[5], d)
			}
		})
	}
}
