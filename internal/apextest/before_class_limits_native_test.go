package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestBeforeClassLimitsNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_before_class"
	const oracle = fixture + "/org.tsv"
	rows := readReleaseGateTSV(t, oracle, "ledger,api,route,case,observation")
	template, err := os.ReadFile(filepath.Join(fixture, "ProbeBeforeLimits.cls.template"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 19 {
		t.Fatalf("captured %d source versions, want 19", len(rows))
	}
	for i, row := range rows {
		version := strconv.Itoa(50 + i)
		name := "ProbeBeforeLimits" + version
		api := version + ".0"
		if row[0] != "1667" || row[1] != api || row[2] != "integration" || row[3] != name+".verify" {
			t.Fatalf("unexpected native row %v", row)
		}
		t.Run(api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE BeforeClass counters and seed data internal/apextest/%s:%d integration %s", oracle, i+2, api)
			t.Log(citation)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Enterprise","features":["B2BCommerce","Communities","ApexIntegrationTests"]}`)
			path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, path, strings.ReplaceAll(string(template), "VERSION", version))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			cases := api68RunCases(Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1}))
			if len(cases) != 1 {
				t.Fatalf("%s: got %d test cases", citation, len(cases))
			}
			c := cases[0]
			if c.ClassName != name || c.MethodName != "verify" || c.EntryNotRun || c.Status != testreport.StatusFail || c.Problem == nil || !strings.HasSuffix(c.Problem.Type, "AssertException") {
				t.Fatalf("%s: unexpected method result %+v", citation, c)
			}
			if got := "Fail | " + c.Problem.ResultMessage(); got != row[4] {
				t.Errorf("%s: Glade %q, native %q", citation, got, row[4])
			}
		})
	}
}
