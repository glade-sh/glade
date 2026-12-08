package project_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Exercise the same selected components through both the compiler and test
// discovery. Each entry is a separate project opened from its SampleType3 root.
func TestForceIgnoreProjectLoading(t *testing.T) {
	const all = "DropTest,KeepTest"
	for _, tc := range []struct {
		name, rules, want string
	}{
		{"absent", "", all},
		{"empty", "", all},
		{"comments and blanks", "# ignored line\n\n   \n# another", all},
		{"CRLF", "# a comment\r\nDropTest.cls*\r\n", "KeepTest"},
		{"no final newline", "DropTest.cls*", "KeepTest"},
		{"negation", "*.cls*\n!KeepTest.cls*", "KeepTest"},
		{"globstar", "force-app/**/DropTest.cls*", "KeepTest"},
		{"directory", "archive/\n!**/DropTest.cls*", "KeepTest"},
		{"SampleType3 root", "/force-app/main/archive/classes/DropTest.cls*", "KeepTest"},
		{"symlink", "DropTest.cls*", "KeepTest"},
		{"unreadable shadows outer", "DropTest.cls*", all},
		{"missing package", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, "SampleType3")
			write := func(path, body string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0644); err != nil {
					t.Fatal(err)
				}
			}
			pkg := "force-app"
			if tc.name == "missing package" {
				pkg = "missing"
			}
			write(filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"`+pkg+`","default":true}]}`)
			for dir, name := range map[string]string{"default": "KeepTest", "archive": "DropTest"} {
				path := filepath.Join(root, "force-app", "main", dir, "classes", name+".cls")
				write(path, "@IsTest private class "+name+" { @IsTest static void checkSelection() {} }")
				write(path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
			}
			path := filepath.Join(root, ".forceignore")
			switch tc.name {
			case "absent", "missing package":
			case "symlink":
				target := filepath.Join(parent, "source-rules")
				write(target, tc.rules)
				if err := os.Symlink(target, path); err != nil {
					t.Fatal(err)
				}
			case "unreadable shadows outer":
				write(filepath.Join(parent, ".forceignore"), "KeepTest.cls*")
				write(path, tc.rules)
				if err := os.Chmod(path, 0); err != nil {
					t.Fatal(err)
				}
				if _, err := os.ReadFile(path); err == nil {
					// Privileged users can read mode 000. A directory gives
					// ReadFile a deterministic error for those users too.
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(path, 0755); err != nil {
						t.Fatal(err)
					}
				}
			default:
				write(path, tc.rules)
			}

			for _, tracked := range []bool{false, true} {
				var view *inputview.View
				if tracked {
					view = inputview.New()
				}
				p, err := project.LoadForBuild(root, view)
				if tc.name == "missing package" {
					if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), pkg) {
						t.Fatalf("tracked=%v: missing package error = %v", tracked, err)
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				idx, artifacts := typesys.BuildWithArtifacts(p, schema.Schema{})
				compiled, err := apextest.CompileProjectRuntimeForProject(idx, p, artifacts)
				if err != nil {
					t.Fatal(err)
				}
				var classes, methods []string
				for _, c := range compiled.Classes {
					if c.IsTest {
						classes = append(classes, c.Name)
					}
				}
				for _, c := range apextest.Discover(idx, apextest.Options{}) {
					if c.MethodName != "checkSelection" {
						t.Fatalf("unexpected method %q", c.MethodName)
					}
					methods = append(methods, c.ClassName)
				}
				slices.Sort(classes)
				slices.Sort(methods)
				want := strings.Split(tc.want, ",")
				if !slices.Equal(classes, want) || !slices.Equal(methods, want) {
					t.Errorf("tracked=%v: compiled %v, discovered %v, want %v", tracked, classes, methods, want)
				}
				if err := view.Recheck(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
