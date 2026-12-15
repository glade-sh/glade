package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// NATIVE a Partner Community user with Lead read observes no access to another
// user's Lead when only internal ReadWrite is declared:
// testdata/conformance/partner_lead_external_default/org.tsv.
func TestPartnerLeadExternalDefaultNativeConformance(t *testing.T) {
	const base = "testdata/conformance/partner_lead_external_default"
	rows := readNativeTSV(t, filepath.Join(base, "org.tsv"))
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		api := api
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
			if api == "62.0" || api == "67.0" {
				// Exercise explicit system-mode setup here. The original default-mode
				// update is covered by TestPartnerLeadDefaultActivationNativeConformance.
				classPath := filepath.Join(root, "force-app/main/default/classes/PartnerLeadDefaultTest.cls")
				source, err := os.ReadFile(classPath)
				if err != nil {
					t.Fatal(err)
				}
				updated := strings.Replace(string(source), "a.IsPartner = true; update a;", "a.IsPartner = true; update as system a;", 1)
				if updated == string(source) {
					t.Fatal("missing setup update")
				}
				writeFile(t, classPath, updated)
			}
			want := ""
			for _, row := range rows {
				if row["api"] == api {
					_, want, _ = strings.Cut(row["outcome"], "Assertion Failed: ")
				}
			}
			if want == "" {
				t.Fatalf("no native row for %s", api)
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"PartnerLeadDefaultTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected asserted observation: %+v", run.Summary())
			}
			_, got, _ := strings.Cut(run.Suites[0].Cases[0].Problem.Message, "Assertion Failed: ")
			if got != want {
				t.Errorf("api %s: Glade=%q native=%q", api, got, want)
			}
		})
	}
}

// Named tests complete Account activation with the original default-mode
// update. Both four-query fixtures returned their API 67 observation at
// every source API from 50 through 68. See the fixture org.tsv rows for API
// 62 and grid-retriage-int6/chunks/chunk-10.jsonl at 5c5dde830e4d, lines
// 1556–1573 (ReadWrite) and 2454–2471 (ReadWriteTransfer).
func TestPartnerLeadDefaultActivationNativeConformance(t *testing.T) {
	secureAPIs := []string{"67.0", "68.0"}
	for _, fixture := range []struct {
		family string
		class  string
		apis   []string
	}{
		{"partner_lead_external_default", "PartnerLeadDefaultTest", secureAPIs},
		{"partner_lead_transfer_default", "PartnerLeadDefaultTest", secureAPIs},
		{"partner_lead_access_modes", "PartnerLeadSharingTest", nativeAPIs50Through68()},
		{"partner_lead_manual_read", "PartnerLeadSharingTest", secureAPIs},
		{"partner_lead_transfer_manual_read", "PartnerLeadSharingTest", nativeAPIs50Through68()},
	} {
		base := filepath.Join("testdata/conformance", fixture.family)
		var want string
		for _, row := range readNativeTSV(t, filepath.Join(base, "org.tsv")) {
			if row["api"] == "67.0" {
				_, want, _ = strings.Cut(row["outcome"], "observe=Fail System.AssertException: ")
			}
		}
		if want == "" {
			t.Fatalf("%s: missing native observation", fixture.family)
		}
		for _, api := range fixture.apis {
			t.Run(fixture.family+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
				copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{fixture.class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("expected asserted observation: %+v", run.Summary())
				}
				result := run.Suites[0].Cases[0]
				if result.MethodName != "observe" || result.Status != testreport.StatusFail ||
					result.Problem.Type != "System.AssertException" || result.Problem.Message != want {
					t.Errorf("expected observe to fail with native assertion %q, got %s %s %+v", want, result.MethodName, result.Status, result.Problem)
				}
			})
		}
	}
}
