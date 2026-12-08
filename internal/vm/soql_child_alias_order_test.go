package vm

import "testing"

func TestRound5ChildLookupAliasOrder(t *testing.T) {
	// R5G3-33. The mixed-case toLabel alias and the actual lookup
	// appear as distinct entries, with the lookup first in either SELECT order.
	for _, route := range []string{"anonymous", "istest"} {
		for _, fields := range []string{"Id, toLabel(StageName) aCcOuNtId", "toLabel(StageName) aCcOuNtId, Id"} {
			t.Run(route+"/"+fields, func(t *testing.T) {
				err := runChildLookupProbe(t, "61.0", route, `
List<Account> rows = Database.query('SELECT Id, (SELECT `+fields+` FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE');
Opportunity child = rows[0].Opportunities[0];
System.assertEquals('Opportunity:{AccountId=' + parentId + ', Id=' + child.Id + ', aCcOuNtId=Prospecting}', String.valueOf(child));
Map<String,Object> fields = child.getPopulatedFieldsAsMap();
System.assertEquals(3, fields.size());
System.assertEquals(new List<Object>{parentId, child.Id, 'Prospecting'}, fields.values());
`)
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
