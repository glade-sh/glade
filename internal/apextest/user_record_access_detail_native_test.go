package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The record access of a custom object whose sharing is controlled by its
// parent, as its masters give it: masters that are private, public read only
// and public read/write; a relationship that needs read or read/write access
// to the master; two masters; a detail of a detail; an Account as master. The
// user owns the master, has no share, a Read share or an Edit share, or has a
// role above the owner. An observation is "<master>=<flags>/<level>": what an
// administrator reads for the user. "self" is what the user reads and "rel"
// the relationship projection, where they differ.
//
// NATIVE user-record-access-detail user_record_access_detail/org.tsv istest 50.0,62.0,67.0,68.0
func TestUserRecordAccessDetailMatchesNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "user_record_access_detail")
	native := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
		if native[row["api"]] == nil {
			native[row["api"]] = map[string]string{}
		}
		native[row["api"]][row["id"]] = row["outcome"]
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			if len(native[api]) != 11 {
				t.Fatalf("captured classes = %d, want 11", len(native[api]))
			}
			project := t.TempDir()
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(project, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
			source := filepath.Join(project, "force-app", "main", "default")
			for from, to := range map[string]string{"classes": filepath.Join(source, "classes"), "meta": source} {
				from = filepath.Join(root, from)
				if err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
					if err != nil || entry.IsDir() {
						return err
					}
					content, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					name, err := filepath.Rel(from, path)
					if err != nil {
						return err
					}
					writeFile(t, filepath.Join(to, name), string(content))
					if strings.HasSuffix(name, ".cls") {
						writeFile(t, filepath.Join(to, name+"-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
					}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			var selected []string
			for class := range native[api] {
				selected = append(selected, class)
			}
			slices.Sort(selected)
			run := Run(loadTestIndex(t, project), Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
			glade := map[string]string{}
			for _, suite := range run.Suites {
				for _, test := range suite.Cases {
					if test.Problem != nil {
						glade[suite.Name+"."+test.MethodName] = test.Problem.Message
					}
				}
			}
			for _, class := range selected {
				if class == "OaAboveTest" {
					// Access through the role hierarchy is a server setting
					// (org.hierarchyAccessObjects) that a test run does not have;
					// internal/vm TestControlledDetailRoleHierarchy checks the rule.
					continue
				}
				for _, part := range strings.Split(native[api][class], "; ") {
					method, outcome, _ := strings.Cut(part, "=")
					_, want, ok := strings.Cut(outcome, "OA|")
					if !ok {
						t.Fatalf("%s.%s: native outcome without an observation: %s", class, method, outcome)
					}
					message := glade[class+"."+method]
					if _, got, _ := strings.Cut(message, "OA|"); got != want {
						t.Errorf("%s.%s\n got  %s\n want %s", class, method, message, want)
					}
				}
			}
		})
	}
}
