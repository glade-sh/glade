package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// The probe on a native org lists no User child of OutboundEngmtContentRsrc
// while that object is absent from the global describe (API 62.0 and older);
// the object and its three lookup children appear together at 63.0.
func TestUserOutboundResourceChildRelationshipsGatedByAPI(t *testing.T) {
	for api, want := range map[string]int{"50.0": 0, "56.0": 0, "62.0": 0, "63.0": 3, "67.0": 3, "68.0": 3} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			cls := filepath.Join(root, "force-app/main/default/classes/UserOutboundChildGate.cls")
			writeFile(t, cls, fmt.Sprintf(`@IsTest
private class UserOutboundChildGate {
    @IsTest static void observe() {
        Integer n = 0;
        for (Schema.ChildRelationship edge : User.SObjectType.getDescribe().getChildRelationships()) {
            if (String.valueOf(edge.getChildSObject()) == 'OutboundEngmtContentRsrc') n++;
        }
        System.assertEquals(%d, n);
        System.assertEquals(%t, Schema.getGlobalDescribe().containsKey('OutboundEngmtContentRsrc'));
    }
}`, want, want != 0))
			writeFile(t, cls+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"UserOutboundChildGate"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("missing case: %+v", run)
			}
			if p := run.Suites[0].Cases[0].Problem; p != nil {
				t.Fatalf("API %s: %s", api, p.Message)
			}
		})
	}
}
