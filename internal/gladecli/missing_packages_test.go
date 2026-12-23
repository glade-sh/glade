package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// TestMissingPackageProjects checks and tests projects that name types no
// loaded source has. A package can supply such a type in the org that runs the
// tests, so a class that only a missing package makes wrong still runs, and
// glade check still reports it.
//
// Broken uses Cedar__c and CedarHelper in a way that is an error in every
// project. With the source of acme loaded, that error does not stop the other
// classes that use the two types. With no dependency at all the two types do
// not exist, so Salesforce rejects each class that uses them
// (testdata/conformance/absent_type_uses).
func TestMissingPackageProjects(t *testing.T) {
	const pass, reject = "pass", "compile_error"
	for _, project := range []struct {
		name string
		// failing are the classes glade check reports an error for. The error of
		// a dependency that is not loaded has no file, which is "." here.
		failing []string
		tests   map[string]string
	}{
		{"loaded", []string{"Argument", "Broken", "ClassArgument", "Walk", "Read", "Save"}, map[string]string{
			"ArgumentTest": pass, "BrokenTest": reject, "ClassArgumentTest": pass, "WalkTest": pass, "ReadTest": pass, "SaveTest": pass,
			"PackageObjectTest": pass, "PackageUseTest": pass,
		}},
		{"declared", []string{".", "Broken", "Walk", "PackageUse"}, map[string]string{
			"BrokenTest": reject, "WalkTest": pass, "PackageObjectTest": reject, "PackageUseTest": reject,
		}},
		{"undeclared", []string{"Broken", "Walk", "PackageObject", "PackageUse"}, map[string]string{
			"BrokenTest": reject, "WalkTest": reject, "PackageObjectTest": pass, "PackageUseTest": reject,
		}},
		{"own-namespace", []string{"PackageObject"}, map[string]string{"OwnTest": pass, "PackageObjectTest": reject}},
	} {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			t.Run(project.name+"/"+api, func(t *testing.T) {
				root := missingPackageProject(t, project.name, api)
				var report struct {
					Diagnostics []diagnostic.Diagnostic `json:"diagnostics"`
					Tests       []struct {
						ClassName string `json:"className"`
						Status    string `json:"status"`
						Problem   struct {
							Message string `json:"message"`
						} `json:"problem"`
					} `json:"tests"`
				}
				run := func(args ...string) int {
					t.Helper()
					var stdout, stderr bytes.Buffer
					code := Run(context.Background(), append(args, "--project", root, "--json", "--no-cache", "--no-progress"), &stdout, &stderr)
					if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
						t.Fatalf("%v: %s %s", err, &stdout, &stderr)
					}
					return code
				}

				code := run("check")
				failing, want := make(map[string]bool), make(map[string]bool)
				for _, d := range report.Diagnostics {
					if d.Severity == diagnostic.Error {
						failing[strings.TrimSuffix(filepath.Base(d.File), ".cls")] = true
					}
				}
				for _, class := range project.failing {
					want[class] = true
				}
				if !maps.Equal(failing, want) {
					t.Errorf("check reports errors in %v, want %v: %+v", failing, want, report.Diagnostics)
				}
				if (code != 0) != (len(want) != 0) {
					t.Errorf("check exits with %d", code)
				}

				run("test", "--no-serve", "--parallelism", "1")
				got := make(map[string]string)
				for _, result := range report.Tests {
					got[result.ClassName] = result.Status
				}
				if !maps.Equal(got, project.tests) {
					t.Errorf("tests %v, want %v: %+v", got, project.tests, report.Tests)
				}
			})
		}
	}
}

// missingPackageProject copies a project of testdata/missing_packages and saves
// its classes at an API version.
func missingPackageProject(t *testing.T, name, api string) string {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join("testdata", "missing_packages", name)
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(root, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if entry.Name() == "sfdx-project.json" {
			data = bytes.Replace(data, []byte(`"62.0"`), []byte(`"`+api+`"`), 1)
		}
		if filepath.Ext(path) == ".cls" {
			meta := `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`
			if err := os.WriteFile(target+"-meta.xml", []byte(meta), 0o600); err != nil {
				return err
			}
		}
		return os.WriteFile(target, data, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}
