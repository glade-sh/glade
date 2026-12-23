package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// TestManagedPackageReferences checks and tests one project against the same
// package as source, as an artifact built here, and as an artifact built by
// v0.4.3, which lists no enum constants.
func TestManagedPackageReferences(t *testing.T) {
	const fixture = "testdata/managed_package_references"
	built := filepath.Join(t.TempDir(), "nslib.glade-package.json")
	library := copyReferenceProject(t, filepath.Join(fixture, "nslib"), "62.0")
	runReferenceCLI(t, nil, "package", "build", "--project", library, "--namespace", "nslib", "--version", "1.2.3.4", "--output", built, "--json")
	// An artifact stands alone: the source it was built from is not there.
	if err := os.RemoveAll(library); err != nil {
		t.Fatal(err)
	}
	released, err := filepath.Abs(filepath.Join(fixture, "nslib-v0.4.3.glade-package.json"))
	if err != nil {
		t.Fatal(err)
	}
	wrong := []string{"WrongAfterVariable", "WrongArgument", "WrongCall", "WrongCast", "WrongConstant", "WrongDeclaration", "WrongHidden", "WrongLabel", "WrongNew", "WrongParent", "WrongType"}
	for _, dependency := range []struct {
		name, artifact string
		wrong          []string
		tests          []string
	}{
		{"built", built, wrong, []string{"variables", "switches", "values"}},
		{"v0.4.3", released, slices.DeleteFunc(slices.Clone(wrong), func(class string) bool { return class == "WrongConstant" }), []string{"variables", "switches"}},
	} {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			t.Run(dependency.name+"/"+api, func(t *testing.T) {
				root := copyReferenceProject(t, filepath.Join(fixture, "app"), api)
				writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies:\n    - namespace: nslib\n      artifactPath: "+dependency.artifact+"\n      version: 1.2.3.4\n")
				var report struct {
					Diagnostics []diagnostic.Diagnostic `json:"diagnostics"`
					Tests       []struct {
						MethodName string `json:"methodName"`
						Status     string `json:"status"`
						Problem    struct {
							Message string `json:"message"`
						} `json:"problem"`
					} `json:"tests"`
				}
				runReferenceCLI(t, &report, "check", "--project", root, "--json", "--no-cache", "--no-progress")
				var failing, messages []string
				for _, d := range report.Diagnostics {
					if class := strings.TrimSuffix(filepath.Base(d.File), ".cls"); d.Severity == diagnostic.Error && !slices.Contains(failing, class) {
						failing = append(failing, class)
						messages = append(messages, class+": "+d.Message)
					}
				}
				slices.Sort(failing)
				if !slices.Equal(failing, dependency.wrong) {
					t.Errorf("check reports errors in %v, want %v:\n%s", failing, dependency.wrong, strings.Join(messages, "\n"))
				}
				runReferenceCLI(t, &report, "test", "--project", root, "--json", "--no-cache", "--no-progress", "--no-serve", "--parallelism", "1")
				for _, result := range report.Tests {
					if slices.Contains(dependency.tests, result.MethodName) && result.Status != "pass" {
						t.Errorf("%s: %s %s", result.MethodName, result.Status, result.Problem.Message)
					} else {
						t.Logf("%s: %s %s", result.MethodName, result.Status, result.Problem.Message)
					}
				}
				if len(report.Tests) != 3 {
					t.Errorf("ran %d tests", len(report.Tests))
				}
			})
		}
	}
}

func runReferenceCLI(t *testing.T, report any, args ...string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), args, &stdout, &stderr)
	if report == nil {
		if code != 0 {
			t.Fatalf("%v exits with %d: %s", args, code, &stderr)
		}
		return
	}
	if err := json.Unmarshal(stdout.Bytes(), report); err != nil {
		t.Fatalf("%v: %s %s", err, &stdout, &stderr)
	}
}

// copyReferenceProject copies a project and saves its classes at an API version.
func copyReferenceProject(t *testing.T, source, api string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".cls") {
			writeTestFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}
