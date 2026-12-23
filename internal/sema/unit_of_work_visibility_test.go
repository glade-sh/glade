package sema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestUnitOfWorkVisibilityUsesResolvedPlatformType(t *testing.T) {
	for _, tc := range []struct {
		name, body     string
		shadow, reject bool
	}{
		{"qualified", "System.Database.UnitOfWork work = new System.Database.UnitOfWork();", false, true},
		{"unqualified", "Database.UnitOfWork work = new Database.UnitOfWork();", false, true},
		{"public platform type", "System.Database.DMLOptions opts = new System.Database.DMLOptions();", false, false},
		{"project type", "Database.UnitOfWork work = new Database.UnitOfWork();", true, false},
		{"qualified with shadow", "System.Database.UnitOfWork work = new System.Database.UnitOfWork();", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "ProbeTest.cls")
			writeSemaFile(t, path, "@IsTest private class ProbeTest { @IsTest static void observe() { "+tc.body+" } }")
			files := []string{path}
			if tc.shadow {
				shadow := filepath.Join(root, "Database.cls")
				writeSemaFile(t, shadow, "public class Database { public class UnitOfWork {} }")
				files = append(files, shadow)
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: files}, schema.Schema{})
			checks := map[string]Result{"saved": Analyze(index)}
			if !tc.shadow {
				checks["anonymous"] = AnalyzeAnonymous(typesys.Index{}, tc.body, "67.0")
			}
			for route, result := range checks {
				if !tc.reject && result.HasErrors() {
					t.Errorf("%s diagnostics = %v, want acceptance", route, result.Diagnostics)
				}
				if tc.reject {
					found := false
					for _, diag := range result.Diagnostics {
						found = found || diag.Message == "Type is not visible: Database.UnitOfWork"
					}
					if !found {
						t.Errorf("%s diagnostics = %v, want UnitOfWork visibility refusal", route, result.Diagnostics)
					}
					// g2p_insert_neighbors/org.tsv Work_single: a declaration and its
					// own `new` report once, at the declared type.
					if route == "saved" {
						source, err := os.ReadFile(path)
						if err != nil {
							t.Fatal(err)
						}
						want := strings.Index(string(source), tc.body)
						if len(result.Diagnostics) != 1 || result.Diagnostics[0].Range == nil || result.Diagnostics[0].Range.Start.Offset != want {
							t.Errorf("saved diagnostics = %v, want one at offset %d", result.Diagnostics, want)
						}
					}
				}
			}
		})
	}
}
