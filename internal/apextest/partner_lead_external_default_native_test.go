package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE a Partner Community user with Lead read observes no access to another
// user's Lead when only internal ReadWrite is declared:
// testdata/conformance/partner_lead_external_default/org.tsv:2-3 istest 62.0 67.0.
func TestPartnerLeadExternalDefaultNativeConformance(t *testing.T) {
	const base = "testdata/conformance/partner_lead_external_default"
	rows := readNativeTSV(t, filepath.Join(base, "org.tsv"))
	for _, api := range []string{"62.0", "67.0"} {
		api := api
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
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

// Both named API 67 and API 68 native replays completed Account activation
// with the fixture's original default-mode update and gave the API 67 rows.
func TestPartnerLeadDefaultActivationNativeConformance(t *testing.T) {
	for _, fixture := range []struct {
		family string
		class  string
	}{
		{"partner_lead_external_default", "PartnerLeadDefaultTest"},
		{"partner_lead_transfer_default", "PartnerLeadDefaultTest"},
		{"partner_lead_access_modes", "PartnerLeadSharingTest"},
		{"partner_lead_manual_read", "PartnerLeadSharingTest"},
		{"partner_lead_transfer_manual_read", "PartnerLeadSharingTest"},
	} {
		base := filepath.Join("testdata/conformance", fixture.family)
		var want string
		for _, row := range readNativeTSV(t, filepath.Join(base, "org.tsv")) {
			if row["api"] == "67.0" {
				_, want, _ = strings.Cut(row["outcome"], "Assertion Failed: ")
			}
		}
		if want == "" {
			t.Fatalf("%s: missing native observation", fixture.family)
		}
		for _, api := range []string{"67.0", "68.0"} {
			t.Run(fixture.family+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
				copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{fixture.class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("expected asserted observation: %+v", run.Summary())
				}
				message := run.Suites[0].Cases[0].Problem.Message
				if _, got, _ := strings.Cut(message, "Assertion Failed: "); got != want {
					t.Errorf("native=%q; Glade=%q", want, message)
				}
			})
		}
	}
}
