package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSavedTestNativeLimitsAndRequiredFields(t *testing.T) {
	for _, family := range []string{"g2p_saved_submission_limits", "g2p_insert_fields"} {
		dir := filepath.Join("testdata", "conformance", family)
		path := filepath.Join(dir, "org.tsv")
		rows := readReleaseGateTSV(t, path, "api,route,class,method,outcome,message")
		sources, err := filepath.Glob(filepath.Join(dir, "*.cls"))
		if err != nil || len(sources) == 0 {
			t.Fatalf("probe classes for %s: %v", family, err)
		}
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			t.Run(family+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				replacements := make([]string, 0, 2*len(sources))
				for _, src := range sources {
					name := strings.TrimSuffix(filepath.Base(src), ".cls")
					replacements = append(replacements, name, strings.TrimSuffix(name, "V")+strconv.Itoa(version))
				}
				names := strings.NewReplacer(replacements...)
				for _, src := range sources {
					body, err := os.ReadFile(src)
					if err != nil {
						t.Fatal(err)
					}
					class := filepath.Join(root, "force-app/main/default/classes", names.Replace(filepath.Base(src)))
					writeFile(t, class, names.Replace(string(body)))
					writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				}
				run := Run(loadTestIndex(t, root), Options{LimitMode: vm.LimitModeStrict, Parallelism: 1, NoDiskCache: true})
				type result struct{ outcome, message string }
				got := map[string]result{}
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						r := result{outcome: string(c.Status)}
						if c.Problem != nil {
							r.message = c.Problem.Type + ": " + c.Problem.NativeResultMessage()
						}
						key := c.ClassName + "." + c.MethodName
						if _, exists := got[key]; exists {
							t.Fatalf("duplicate Glade method %s", key)
						}
						got[key] = r
					}
				}
				count := 0
				for i, row := range rows {
					if row[0] != api {
						continue
					}
					count++
					key := row[2] + "." + row[3]
					citation := fmt.Sprintf("NATIVE %s %s:%d %s %s", key, path, i+2, row[1], api)
					have, ok := got[key]
					// A captured method terminates with a probe assertion or a governor exception.
					if !ok || row[4] != "Fail" || have.outcome != string(testreport.StatusFail) || have.message != row[5] {
						t.Errorf("%s: Glade %q %q, native %q %q", citation, have.outcome, have.message, row[4], row[5])
					}
					delete(got, key)
				}
				if count == 0 || len(got) != 0 {
					t.Fatalf("native rows %d, unpaired Glade methods %v", count, got)
				}
			})
		}
	}
}
