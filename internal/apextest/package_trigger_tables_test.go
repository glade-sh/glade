package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE local trigger dispatch package_trigger_tables/org.tsv:2-9
// anonymous and @IsTest at 50.0, 62.0, 67.0 and 68.0.
func TestPackageTriggerTables(t *testing.T) {
	const fixture = "testdata/conformance/package_trigger_tables"
	read := func(file string) string { return readTestFile(t, filepath.Join(fixture, file)) }
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:]
	if len(rows) != 8 {
		t.Fatalf("got %d trigger observations", len(rows))
	}
	inBothTiers(t, func(t *testing.T) {
		for _, row := range rows {
			cells := strings.Split(row, "\t")
			api, route, want := cells[0], cells[1], cells[2]
			t.Run(route+"/"+api, func(t *testing.T) {
				root := emptyProjectAtAPI(t, api)
				dir := filepath.Join(root, "force-app/main/default")
				for _, name := range []string{"GladeRtObj__c", "gladens004__GladeRtObj__c"} {
					writeFile(t, filepath.Join(dir, "objects", name, name+".object-meta.xml"), read("GladeRtObj__c.object-meta.xml"))
				}
				writeFile(t, filepath.Join(dir, "triggers/LocalGuard.trigger"), read("LocalGuard.trigger"))
				writeFile(t, filepath.Join(dir, "triggers/LocalGuard.trigger-meta.xml"), `<ApexTrigger><apiVersion>`+api+`</apiVersion><status>Active</status></ApexTrigger>`)
				if route == "anonymous" {
					writeFile(t, filepath.Join(dir, "permissionsets/LocalAccess.permissionset-meta.xml"), read("LocalAccess.permissionset-meta.xml"))
					if got := accessModeOutcome(t, loadTestIndex(t, root), read("insert.apex"), api, "LocalAccess"); got != want {
						t.Fatalf("native = %s, glade = %s", want, got)
					}
					return
				}
				if route != "istest" || want != "distinctTables=Pass" {
					t.Fatalf("unexpected observation %s", row)
				}
				writeFile(t, filepath.Join(dir, "classes/CheckTables.cls"), read("CheckTables.cls"))
				writeFile(t, filepath.Join(dir, "classes/CheckTables.cls-meta.xml"), `<ApexClass><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					t.Fatalf("%+v: %s", s, firstRunProblem(run))
				}
			})
		}
	})
}
