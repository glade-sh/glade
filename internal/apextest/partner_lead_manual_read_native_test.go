package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// NATIVE a Partner Community user sees neither unshared Lead, then sees the
// one with a manual Read share, through direct access rows, COUNT and SELECT:
// testdata/conformance/partner_lead_manual_read/org.tsv:2-20 istest 50.0 through 68.0.
func TestPartnerLeadManualReadNativeConformance(t *testing.T) {
	const base = "testdata/conformance/partner_lead_manual_read"
	for _, row := range partnerLeadNativeRows(t, base) {
		api := row["api"]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
			_, want, _ := strings.Cut(row["outcome"], "Assertion Failed: ")
			if want == "" {
				t.Fatalf("missing native assertion at API %s", api)
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"PartnerLeadSharingTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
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

// Replay the saved test with its original default-mode Account activation.
func TestPartnerLeadManualReadSourceVersions(t *testing.T) {
	const base = "testdata/conformance/partner_lead_manual_read"
	rows := readNativeTSV(t, filepath.Join(base, "versioned-test.tsv"))
	if len(rows) != 19 {
		t.Fatalf("got %d native rows, want one per API from 50.0 through 68.0", len(rows))
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		if row["api"] != api {
			t.Fatalf("expected native row for API %s, got %s", api, row["api"])
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"PartnerLeadSharingTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved-test observation, got %+v", run.Summary())
			}
			got := run.Suites[0].Cases[0]
			if got.ClassName != "PartnerLeadSharingTest" || got.MethodName != "observe" || got.Status != testreport.StatusFail {
				t.Fatalf("expected PartnerLeadSharingTest.observe to fail, got %s.%s %s", got.ClassName, got.MethodName, got.Status)
			}
			problem := got.Problem
			if problem == nil || problem.Type != "System.AssertException" || problem.Message != row["message"] {
				t.Fatalf("got %+v, want %q", problem, row["message"])
			}
		})
	}
}
