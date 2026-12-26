package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// TestJobInterfacesNativeConformance submits classes that implement several
// system interfaces, one, or none of those that the call wants.
//
// NATIVE classes with several job interfaces testdata/conformance/job-interfaces/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func TestJobInterfacesNativeConformance(t *testing.T) {
	nativeJobRows{set: "job-interfaces", versions: 4}.check(t)
}

// TestJobArgumentCompileNativeConformance saves classes that submit a variable
// of a type that is no batch or schedule.
//
// NATIVE the type of a submitted job testdata/conformance/job-interfaces/compile.tsv isTest 50.0, 62.0, 67.0, 68.0
func TestJobArgumentCompileNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "job-interfaces")
	raw, err := os.ReadFile(filepath.Join(dir, "compile.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	classes, err := filepath.Glob(filepath.Join(dir, "project", "force-app", "main", "default", "classes", "*.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			save := func(name, source string) {
				path := filepath.Join(root, "force-app", "main", "default", "classes", name)
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			for _, path := range classes {
				source, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				save(filepath.Base(path), string(source))
			}
			want := map[string]string{}
			for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
				cells := strings.SplitN(line, "\t", 5)
				want[cells[0]+".cls"] = cells[3]
				save(cells[0]+".cls", cells[4])
			}
			got := map[string]string{}
			for _, d := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
				if name := filepath.Base(d.File); got[name] == "" {
					if got[name] = d.NativeMessage; got[name] == "" {
						got[name] = d.Message
					}
				}
			}
			for name, message := range want {
				if got[name] != message {
					t.Errorf("%s: native %q; Glade %q", name, message, got[name])
				}
				delete(got, name)
			}
			for name, message := range got {
				t.Errorf("%s: accepted natively; Glade %q", name, message)
			}
		})
	}
}
