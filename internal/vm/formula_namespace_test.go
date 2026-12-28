package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Recalculating a field must not erase a separate field in the same definition.
func TestFormulaRecalculationPreservesNamespaceTwins(t *testing.T) {
	for tier, bound := range map[string]bool{"bound": true, "interpreter": false} {
		t.Run(tier, func(t *testing.T) {
			defer SetBoundTier(bound)()
			for route, call := range map[string]string{
				"record": "a.recalculateFormulas();",
				"list":   "System.assert(Formula.recalculateFormulas(new List<SObject>{a})[0].isSuccess());",
			} {
				t.Run(route, func(t *testing.T) {
					org := testDataOrg()
					fields := org.Objects["Account"].Definition.Fields
					for _, name := range []string{"Echo__c", "pkg__Other__c", "Blank__c"} {
						fields[name] = storage.Field{APIName: name, Type: storage.FieldString}
					}
					for _, name := range []string{"pkg__Echo__c", "Other__c", "pkg__Blank__c"} {
						formula := "Name"
						if name == "pkg__Blank__c" {
							formula = "Phone"
						}
						fields[name] = storage.Field{APIName: name, Type: storage.FieldCalculated, DisplayType: "STRING", Formula: formula}
					}
					machine := New(nil)
					machine.SetOrg(&org)
					program, err := CompileAnonymousWithOptions(`
Account a = new Account(Name='computed', Echo__c='local', pkg__Other__c='managed', Blank__c='kept');
`+call+`
System.assertEquals('local', a.get('Echo__c'));
System.assertEquals('managed', a.get('pkg__Other__c'));
System.assertEquals('kept', a.get('Blank__c'));
System.assertEquals('computed', a.pkg__Echo__c);
System.assertEquals('computed', a.Other__c);
System.assertEquals(null, a.pkg__Blank__c);
`, CompileOptions{APIVersion: "68.0"})
					if err != nil {
						t.Fatal(err)
					}
					if _, err = machine.Execute(program); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}
