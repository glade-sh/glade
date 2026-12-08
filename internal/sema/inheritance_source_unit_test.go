package sema

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestInheritanceContractsKeepDuplicateSourceUnitsIndependent(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		name := "interface-new-implementation-old"
		if reverse {
			name = "interface-old-implementation-new"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			var paths []string
			for _, unit := range []string{"old", "new", "invalid"} {
				unitRoot := filepath.Join(root, unit)
				if err := os.MkdirAll(filepath.Join(unitRoot, "force-app", "classes"), 0755); err != nil {
					t.Fatal(err)
				}
				writeSemaFile(t, filepath.Join(unitRoot, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
				members, implementation := "", ""
				if unit != "old" {
					members = "Result fetch(String key);"
				}
				if unit == "new" {
					implementation = "public Result fetch(String key) { return null; }"
				}
				for name, source := range map[string]string{
					"Result":         "public class Result {}",
					"Port":           "public interface Port {" + members + "}",
					"Implementation": "public class Implementation implements Port {" + implementation + "}",
				} {
					path := filepath.Join(unitRoot, "force-app", "classes", name+".cls")
					writeSemaFile(t, path, source)
					paths = append(paths, path)
				}
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: paths}, schema.Schema{})
			// Equal Apex names have no cross-project precedence contract. Exercise
			// conflicting global winners so neither traversal order masks leakage.
			sort.Slice(index.Types, func(i, j int) bool {
				left, right := index.Types[i], index.Types[j]
				if left.Name != right.Name {
					return left.Name < right.Name
				}
				preferNew := left.Name == "Port"
				if reverse {
					preferNew = !preferNew
				}
				rank := func(file string) int {
					if strings.Contains(file, string(filepath.Separator)+"invalid"+string(filepath.Separator)) {
						return 2
					}
					isNew := strings.Contains(file, string(filepath.Separator)+"new"+string(filepath.Separator))
					if isNew == preferNew {
						return 0
					}
					return 1
				}
				return rank(left.File) < rank(right.File)
			})
			result := Analyze(index)
			invalidRejected := false
			for _, d := range result.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				if d.Code != "GLADESEMA017" || !strings.Contains(d.File, string(filepath.Separator)+"invalid"+string(filepath.Separator)) {
					t.Fatalf("independent valid unit rejected: %#v", d)
				}
				invalidRejected = true
			}
			if !invalidRejected {
				t.Fatalf("missing implementation in its own source unit was accepted: %#v", result.Diagnostics)
			}
		})
	}
}

func TestOmittedOverrideAccessUsesSuperclassFromOwnSourceUnit(t *testing.T) {
	root := t.TempDir()
	var paths []string
	children := make(map[string]string)
	for _, access := range []string{"public", "protected"} {
		unit := filepath.Join(root, access)
		classes := filepath.Join(unit, "force-app", "classes")
		if err := os.MkdirAll(classes, 0o755); err != nil {
			t.Fatal(err)
		}
		writeSemaFile(t, filepath.Join(unit, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
		base, child := filepath.Join(classes, "Base.cls"), filepath.Join(classes, "Child.cls")
		writeSemaFile(t, base, "public virtual class Base { "+access+" virtual void run() {} }")
		writeSemaFile(t, child, "public class Child extends Base { override void run() {} }")
		paths = append(paths, base, child)
		children[access] = child
	}
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: paths}, schema.Schema{})
	for _, first := range []string{"public", "protected"} {
		t.Run(first, func(t *testing.T) {
			firstBase := filepath.Join(root, first, "force-app", "classes", "Base.cls")
			sort.SliceStable(index.Types, func(i, j int) bool {
				return index.Types[i].File == firstBase && index.Types[j].File != firstBase
			})
			got := make(map[string][]string)
			for _, d := range Analyze(index).Diagnostics {
				if d.Severity == diagnostic.Error {
					got[d.File] = append(got[d.File], d.Message)
				}
			}
			want := map[string][]string{
				children["public"]: {
					"Cannot reduce the visibility of method: void Child.run()",
					"override methods require at least one of the following global, public, protected",
				},
				// apex_access_modifier_boundary/org.tsv rejects a protected base with
				// the native visibility diagnostic; the explicit-modifier message is
				// the local trailing diagnostic.
				children["protected"]: {
					"Cannot reduce the visibility of method: void Child.run()",
					`override method "run" requires an explicit protected, public, or global access modifier in API version 65.0 or later`,
				},
			}
			for file, messages := range want {
				if !slices.Equal(got[file], messages) {
					t.Errorf("%s diagnostics = %q, want %q", file, got[file], messages)
				}
			}
		})
	}
}
