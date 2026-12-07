package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestContactDefaultQueryFieldAccessNativeConformance(t *testing.T) {
	const missingColumn = "No such column 'ProbeField__c' on entity 'Contact'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names."
	// The native test failed on its first ungranted Contact Text
	// field. A reduced capture verified the default, explicit system-mode,
	// and assigned permission-set routes at source APIs 66, 67, and 68.
	for _, api := range []string{"66.0", "67.0", "68.0"} {
		for _, grant := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/granted=%t", api, grant), func(t *testing.T) {
				root := t.TempDir()
				base := filepath.Join(root, "force-app/main/default")
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
				for _, field := range []string{"ProbeField__c", "ProbeOther__c"} {
					writeFile(t, filepath.Join(base, "objects/Contact/fields", field+".field-meta.xml"),
						"<CustomField><fullName>"+field+"</fullName><label>"+field+"</label><length>255</length><required>false</required><type>Text</type></CustomField>")
				}
				writeFile(t, filepath.Join(base, "permissionsets/ContactProbeGrant.permissionset-meta.xml"), `
<PermissionSet>
  <fieldPermissions><editable>false</editable><field>Contact.ProbeField__c</field><readable>true</readable></fieldPermissions>
  <fieldPermissions><editable>false</editable><field>Contact.ProbeOther__c</field><readable>true</readable></fieldPermissions>
  <label>Contact probe grant</label>
</PermissionSet>`)
				if grant {
					writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [ContactProbeGrant]\n")
				}
				path := filepath.Join(base, "classes/ContactQueryProbe.cls")
				writeFile(t, path, `
@IsTest private class ContactQueryProbe {
    @IsTest static void defaultQuery() {
        List<Contact> rows = [SELECT ProbeField__c, ProbeOther__c FROM Contact];
        System.assertEquals(0, rows.size());
    }
    @IsTest static void systemModeQuery() {
        List<Contact> rows = [SELECT ProbeField__c FROM Contact WITH SYSTEM_MODE];
        System.assertEquals(0, rows.size());
    }
}
`)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ContactQueryProbe"}, NoDiskCache: true, Parallelism: 1})
				if run.Summary().Total != 2 {
					t.Fatalf("expected two test methods, got %+v", run.Summary())
				}
				for _, suite := range run.Suites {
					for _, row := range suite.Cases {
						if api != "66.0" && !grant && row.MethodName == "defaultQuery" {
							if row.Status != testreport.StatusFail || row.Problem == nil || row.Problem.Type != "System.QueryException" || row.Problem.Message != missingColumn {
								t.Errorf("%s: status %s, problem %+v", row.MethodName, row.Status, row.Problem)
							}
						} else if row.Status != testreport.StatusPass {
							t.Errorf("%s: status %s, problem %+v", row.MethodName, row.Status, row.Problem)
						}
					}
				}
			})
		}
	}
}
