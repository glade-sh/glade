package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Before 59, dynamic SOQL, get and put reach WorkCapacityUsage.ServiceTerritoryId
// in saved tests and anonymous Apex, as the describe field map does from 55.
//
// NATIVE capacity-dynamic-query capacity_field_access/org.tsv:2 istest 55.0
// NATIVE capacity-dynamic-query capacity_field_access/org.tsv:3 istest 56.0
// NATIVE capacity-dynamic-query capacity_field_access/org.tsv:4 istest 58.0
// NATIVE capacity-get capacity_field_access/org.tsv:5 istest 55.0
// NATIVE capacity-get capacity_field_access/org.tsv:6 istest 56.0
// NATIVE capacity-get capacity_field_access/org.tsv:7 istest 58.0
// NATIVE capacity-dynamic-query capacity_field_access/org.tsv:8 anonymous 55.0
// NATIVE capacity-dynamic-query capacity_field_access/org.tsv:9 anonymous 56.0
// NATIVE capacity-dynamic-query capacity_field_access/org.tsv:10 anonymous 58.0
// NATIVE capacity-put-get capacity_field_access/org.tsv:11 anonymous 55.0
// NATIVE capacity-put-get capacity_field_access/org.tsv:12 anonymous 56.0
// NATIVE capacity-put-get capacity_field_access/org.tsv:13 anonymous 58.0
func TestWorkCapacityFieldAccessNative(t *testing.T) {
	fixture := filepath.Join("testdata/conformance", "capacity_field_access")
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 12 {
		t.Fatalf("expected twelve native rows, got %d", len(rows))
	}
	for _, row := range rows {
		source, err := os.ReadFile(filepath.Join(fixture, row["id"]+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			switch row["route"] {
			case "istest":
				_, problem := runTier2SavedProbeWithShape(t, row["api"], map[string]string{row["id"]: string(source)}, row["id"], "probe", plainLookupOrg)
				switch row["success"] {
				case "Passed":
					if problem != nil {
						t.Errorf("Glade failed: %+v\nnative passed", problem)
					}
				case "Failed":
					want := strings.TrimPrefix(row["outcome"], "probe=Fail System.AssertException: ")
					if problem == nil || !strings.Contains(problem.Message, want) {
						t.Errorf("Glade %+v\nnative %q", problem, want)
					}
				default:
					t.Fatalf("unexpected native row %v", row)
				}
			case "anonymous":
				if row["compiled"] != "True" || row["success"] != "True" {
					t.Fatalf("unexpected native row %v", row)
				}
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/.keep"), "")
				got := runAnonymousRouteProbe(t, loadTestIndex(t, root), row["api"], string(source))
				if want := nativeOutcome(row["outcome"]); !strings.Contains(got, want) {
					t.Errorf("Glade %q\nnative %q", got, want)
				}
			default:
				t.Fatalf("unexpected native route %v", row)
			}
		})
	}
}
