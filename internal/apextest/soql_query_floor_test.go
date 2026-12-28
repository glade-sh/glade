package apextest

import (
	"path/filepath"
	"testing"
)

// The rows of these two refusals start at API 50: a class saved before keeps
// the answer of Glade 0.5.4.
func TestMemberTypeAndToLabelRefusalsStartAtTheFloor(t *testing.T) {
	queries := map[string]string{
		"memberType": "SELECT COUNT(Id) c FROM GroupMember WITH SECURITY_ENFORCED GROUP BY UserOrGroup.Type",
		"toLabel":    "SELECT Id, toLabel(Name) n FROM Account",
	}
	for api, passed := range map[string]bool{"48.0": true, "50.0": false} {
		for name, query := range queries {
			t.Run(api+" "+name, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				class := filepath.Join(root, "force-app", "main", "default", "classes", "FloorProbe.cls")
				writeFile(t, class, "@IsTest private class FloorProbe { @IsTest static void run() { Database.query('"+query+"'); } }")
				writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"FloorProbe"}, NoDiskCache: true, Parallelism: 1})
				if summary := run.Summary(); summary.Total != 1 || (summary.Passed == 1) != passed {
					t.Fatalf("passed = %v, want %v: %s", summary.Passed == 1, passed, firstRunProblem(run))
				}
			})
		}
	}
}
