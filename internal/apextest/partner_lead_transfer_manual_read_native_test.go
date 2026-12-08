package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE a Partner Community user sees neither unshared Lead, then sees the
// one with a manual Read share under the ReadWriteTransfer internal model:
// testdata/conformance/partner_lead_transfer_manual_read/org.tsv:2-20 istest 50.0 through 68.0.
func TestPartnerLeadTransferManualReadNativeConformance(t *testing.T) {
	const base = "testdata/conformance/partner_lead_transfer_manual_read"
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
