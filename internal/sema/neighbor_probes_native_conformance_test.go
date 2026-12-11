package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestNeighborProbeDiagnosticsNativeConformance(t *testing.T) {
	const root = "../apextest/testdata/conformance/"
	t.Run("surf_collections_strings", func(t *testing.T) {
		base := filepath.Join(root, "surf_collections_strings/neighbor-probes-r2")
		for _, probe := range []struct{ dir, token string }{
			{"exec/G6-23", ""},
			{"exec/G6-25", "addDays"},
			{"exec/G6-26", "addDays"},
			{"G6-27", "lastDate"},
		} {
			testNeighborProbeDiagnostics(t, filepath.Join(base, probe.dir, "org.tsv"), probe.token)
		}
	})
	t.Run("missing_custom_object_type", func(t *testing.T) {
		tables, err := filepath.Glob(filepath.Join(root, "missing_custom_object_type/neighbor-probes-r2/G6-*/org.tsv"))
		if err != nil || len(tables) == 0 {
			t.Fatalf("find custom object probe tables: %v (%v)", tables, err)
		}
		for _, table := range tables {
			testNeighborProbeDiagnostics(t, table, "")
		}
	})
}

func testNeighborProbeDiagnostics(t *testing.T, table, token string) {
	t.Helper()
	rows := testutil.ReadCaptureTSV(t, table)
	native := filepath.ToSlash(filepath.Join("internal/sema", table))
	for i, row := range rows[1:] {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d %s %s", row[5], native, i+2, row[2], row[1])
			versionDir := testutil.NeighborProbeProject(t, table, row[0], row[1])
			if strings.HasPrefix(row[0], "G6-27-") {
				switch row[1] {
				case "50.0", "62.0", "67.0", "68.0":
				default:
					// The same probe source is replayed at each added API.
					versionDir = filepath.Join(filepath.Dir(versionDir), "v50")
				}
			}
			var result Result
			if row[2] == "anonymous" {
				source, err := os.ReadFile(filepath.Join(versionDir, "run.apex"))
				if err != nil {
					t.Fatal(err)
				}
				result = AnalyzeAnonymous(typesys.Index{}, string(source), row[1])
			} else {
				classPattern := "*.cls"
				switch row[0] {
				case "G6-27-named":
					classPattern = "*Named.cls"
				case "G6-27-istest":
					classPattern = "*Test.cls"
				case "G6-29-constructor":
					versionDir = filepath.Join(versionDir, "constructor")
				case "G6-29-field":
					versionDir = filepath.Join(versionDir, "field")
				}
				paths, err := filepath.Glob(filepath.Join(versionDir, "force-app", "main", "default", "classes", classPattern))
				if err != nil || len(paths) != 1 {
					t.Fatalf("find %s in %s: %v (%v)", classPattern, versionDir, paths, err)
				}
				index := typesys.Build(project.Project{Root: versionDir, SourceAPIVersion: row[1], ApexFiles: paths}, schema.Schema{})
				if index.HasErrors() {
					t.Fatalf("index errors = %+v", index.Diagnostics)
				}
				result = Analyze(index)
			}
			for _, d := range result.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				if d.Range == nil {
					t.Fatalf("diagnostic has no position: %+v", d)
				}
				if row[0] == "G6-23" {
					t.Logf("NATIVE enum-key put rejects String %s:%d %s %s", "internal/"+strings.TrimPrefix(filepath.ToSlash(table), "../"), i+2, row[2], row[1])
					if d.Message != d.NativeMessage {
						t.Fatalf("check diagnostic = %q, want native %q", d.Message, d.NativeMessage)
					}
				}
				if token != "" && (!d.HasNativeTokenRange || d.Range.End.Offset-d.Range.Start.Offset != len(token)) {
					t.Fatalf("expected native %s token range, got %+v", token, d)
				}
				got := fmt.Sprintf("%s @ %d:%d", d.NativeMessage, d.Range.Start.Line, d.Range.Start.Column)
				if got != row[5] {
					t.Fatalf("first diagnostic = %q (%s), want %q", got, d.Message, row[5])
				}
				return
			}
			t.Fatalf("no error diagnostic, want %q", row[5])
		})
	}
}
