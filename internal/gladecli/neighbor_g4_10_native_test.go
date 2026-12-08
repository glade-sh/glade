package gladecli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestG4AnonymousNamedUsersRecordAccessNativeConformance(t *testing.T) {
	const base = "testdata/conformance/anonymous_named_case_lead_access/neighbor-g4-10"
	for _, row := range readCriteriaTSV(t, filepath.Join(base, "org.tsv")) {
		t.Run(row["id"], func(t *testing.T) {
			if strings.Contains(row["id"], "/mixed/") {
				observeG4AnonymousRecordAccess(t, base, row["api"], "../neighbor-g4-8/LarkStandard.apex", "standard.apex", true, row["outcome"])
			} else {
				observeG4AnonymousRecordAccess(t, base, row["api"], "LarkAdmin.apex", "roleless-admin.apex", false, row["outcome"])
			}
		})
	}
}
