package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// Compare every selected method at its captured class API. Each subtest cites
// the source line for its native error or intentional observation assertion.
func TestSavedSetupAndMixedAsyncLimitsNative(t *testing.T) {
	const base = "testdata/conformance"
	const dir = base + "/g2p_test_limits"
	rows, err := readTSV(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+3*19 {
		t.Fatalf("got %d native rows, want 57", len(rows)-1)
	}
	for major := 50; major <= 68; major++ {
		version := fmt.Sprint(major)
		api := version + ".0"
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			render := strings.NewReplacer("LarchQueue", "LarchQueue"+version, "LarchGovernorTest", "LarchGovernorTest"+version, "LarchSetupTest", "LarchSetupTest"+version)
			for _, source := range []string{
				dir + "/LarchSetupTest.cls",
				base + "/g2p_callbacks/LarchGovernorTest.cls",
				base + "/g10/committed_anonymous/r3g6/LarchQueue.cls",
			} {
				b, err := os.ReadFile(source)
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app/main/default/classes", render.Replace(filepath.Base(source)))
				writeFile(t, path, render.Replace(string(b)))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			got := map[string]testreport.Case{}
			run := func(class, method string) {
				r := Run(index, Options{LimitMode: vm.LimitModeStrict, SelectedClasses: []string{class + version}, SelectedMethod: method, Parallelism: 1, NoDiskCache: true})
				for _, suite := range r.Suites {
					for _, c := range suite.Cases {
						got[c.MethodName] = c
					}
				}
			}
			run("LarchGovernorTest", "mixedSubmissions")
			run("LarchSetupTest", "")
			for n, row := range rows[1:] {
				if len(row) != 4 {
					t.Fatal("invalid observation", n+2)
				}
				if row[0] != api {
					continue
				}
				method, observation := row[2], row[3]
				t.Run(method, func(t *testing.T) {
					t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", method, dir, n+2, row[1], api)
					c, ok := got[method]
					if !ok || c.Status != testreport.StatusFail || c.Problem == nil {
						t.Fatalf("missing native failure: %+v", c)
					}
					want := observation
					if method == "mixedSubmissions" {
						want = "System.AssertException: Assertion Failed: G6|" + observation
					} else if !c.EntryNotRun {
						t.Fatal("test method ran after failed setup")
					}
					if actual := c.Problem.Type + ": " + c.Problem.NativeResultMessage(); actual != want {
						t.Errorf("Glade %q, native %q", actual, want)
					}
				})
				delete(got, method)
			}
			if len(got) != 0 {
				t.Errorf("test methods missing native rows: %v", got)
			}
		})
	}
}
