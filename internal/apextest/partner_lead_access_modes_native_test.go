package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// NATIVE a Partner Community user sees neither unshared Lead, then sees the
// one with a manual Read share, through direct access rows and default, USER_MODE and SYSTEM_MODE queries:
// testdata/conformance/partner_lead_access_modes/org.tsv:2-20 istest 50.0 through 68.0.
func TestPartnerLeadAccessModesNativeConformance(t *testing.T) {
	const base = "testdata/conformance/partner_lead_access_modes"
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

func partnerLeadNativeRows(t *testing.T, base string) []map[string]string {
	t.Helper()
	rows := readNativeTSV(t, filepath.Join(base, "org.tsv"))
	for _, api := range nativeAPIs50Through68() {
		if !slices.ContainsFunc(rows, func(row map[string]string) bool { return row["api"] == api }) {
			t.Fatalf("no native row for %s", api)
		}
	}
	return rows
}
