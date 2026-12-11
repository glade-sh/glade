package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The assigned controls in location_describe/org.tsv:135-666 cover APIs 50.0 through 68.0.
func TestLocationDescribeNative(t *testing.T) {
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			org := testDataOrg()
			org.APIVersion = api
			account := org.Objects["Account"]
			account.Definition.Fields["Probe_Point__c"] = storage.Field{APIName: "Probe_Point__c", Type: storage.FieldLocation, DisplayType: "LOCATION"}
			account.Definition.Fields["Probe_Text__c"] = storage.Field{APIName: "Probe_Text__c", Type: storage.FieldString}
			org.Objects["Account"] = account
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`
Map<String, Schema.SObjectField> fields = Account.SObjectType.getDescribe().fields.getMap();
System.assertEquals(true, fields.containsKey('Probe_Point__c'));
System.assertEquals(true, fields.containsKey('Probe_Point__Latitude__s'));
System.assertEquals(true, fields.containsKey('probe_point__longitude__s'));
System.assertEquals('Probe_Point__Latitude__s', fields.get('Probe_Point__Latitude__s').getDescribe().getName());
System.assertEquals('Probe_Point__c', fields.get('Probe_Point__Latitude__s').getDescribe().getCompoundFieldName());
System.assertEquals('Probe_Point__c', fields.get('probe_point__longitude__s').getDescribe().getCompoundFieldName());
System.assertEquals(true, fields.containsKey('Probe_Text__c'));
System.assertEquals(false, fields.containsKey('Probe_Text__Latitude__s'));
System.assertEquals(false, fields.containsKey('Absent__Latitude__s'));
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
