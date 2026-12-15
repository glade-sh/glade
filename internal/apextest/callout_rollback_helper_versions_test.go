package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Run the original assertion both with the fixture's API 62 companion and
// with the companion saved at the same API as the test. Check the complete
// result, including the error from an assertion that also fails on Salesforce.
func checkRollbackHelperVersions(t *testing.T, control, helper, helperSource, class, testSource string) {
	t.Helper()
	const fixture = "testdata/conformance/callout_uncommitted_work/helper_versions/org.tsv"
	want := map[string]string{}
	for _, row := range readScopeRunnerTSV(t, fixture, []string{"control", "test_api", "helper_api", "result"}) {
		if row[0] == control {
			key := row[1] + "/" + row[2]
			if _, duplicate := want[key]; duplicate {
				t.Fatalf("duplicate %s control %s", control, key)
			}
			want[key] = row[3]
		}
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		helpers := []string{api}
		if api != "62.0" {
			helpers = append(helpers, "62.0")
		}
		for _, helperAPI := range helpers {
			key := api + "/" + helperAPI
			t.Run(control+"/"+key, func(t *testing.T) {
				native, ok := want[key]
				if !ok {
					t.Fatalf("missing native control %s", key)
				}
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				if control == "Release" {
					writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["ChangeDataCapture"],"settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`)
				}
				for _, source := range []struct{ name, body, version string }{
					{class, testSource, api}, {helper, helperSource, helperAPI},
				} {
					path := filepath.Join(root, "force-app/main/default/classes", source.name+".cls")
					writeFile(t, path, source.body)
					writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+source.version+"</apiVersion></ApexClass>")
				}
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one test, got %+v", run.Summary())
				}
				got := run.Suites[0].Cases[0]
				if control == "Active" && helperAPI == api && (version == 50 || version == 59 || version == 60) {
					// These singleton captures include the full native Apex stack.
					const table = originalCalloutFixture + "/org.tsv"
					found := false
					for i, row := range readNativeTSV(t, table) {
						if row["api"] != api || row["case"] != "ProbeTest.observe" || row["selection"] != "class" {
							continue
						}
						found = true
						stack := ""
						if got.Problem != nil {
							stack = got.Problem.ApexStackTrace
						}
						if outcome := savedCalloutOutcome(got); outcome != row["outcome"] || stack != row["stack"] {
							t.Fatalf("NATIVE rollback assertion internal/apextest/%s:%d %s %s: Salesforce %q %q, Glade %q %q", table, i+2, row["route"], api, row["outcome"], row["stack"], outcome, stack)
						}
					}
					if !found {
						t.Fatalf("missing saved native rollback assertion at API %s", api)
					}
				}
				if native == "Pass" {
					if got.Status != testreport.StatusPass || got.Problem != nil {
						t.Fatalf("native assertion passed, Glade %+v", got)
					}
					return
				}
				if got.Status != testreport.StatusFail || got.Problem == nil {
					t.Fatalf("native %q, Glade %+v", native, got)
				}
				if message := got.Problem.Type + ": " + got.Problem.Message; message != native {
					t.Fatalf("native %q, Glade %q", native, message)
				}
			})
		}
	}
}
