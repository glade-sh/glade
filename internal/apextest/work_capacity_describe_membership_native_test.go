package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Anonymous Apex sees ServiceTerritoryId in the WorkCapacityUsage describe
// field map before 59, as the saved tests do from 55.
//
// NATIVE capacity-describe capacity_describe_membership/org.tsv:2 anonymous 55.0
// NATIVE capacity-describe capacity_describe_membership/org.tsv:3 anonymous 56.0
// NATIVE capacity-describe capacity_describe_membership/org.tsv:4 anonymous 58.0
func TestWorkCapacityDescribeMembershipNative(t *testing.T) {
	fixture := filepath.Join("testdata/conformance", "capacity_describe_membership")
	apex, err := os.ReadFile(filepath.Join(fixture, "capacity_anon_describe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/.keep"), "")
	index := loadTestIndex(t, root)
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 3 {
		t.Fatalf("expected three native rows, got %d", len(rows))
	}
	for _, row := range rows {
		if row["route"] != "anonymous" || row["compiled"] != "True" || row["success"] != "True" {
			t.Fatalf("unexpected native row %v", row)
		}
		t.Run(row["api"], func(t *testing.T) {
			got := runAnonymousRouteProbe(t, index, row["api"], string(apex))
			if !strings.Contains(got, row["outcome"]) {
				t.Errorf("Glade %q\nnative %q", got, row["outcome"])
			}
		})
	}
}
