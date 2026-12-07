package vm

import "testing"

func TestRound5ChildLookupAliasUpdate(t *testing.T) {
	// R5G3-34. DML rejects the exact alias spelling and saves none
	// of the changes to the rejected record.
	for _, route := range []string{"anonymous", "istest"} {
		t.Run(route, func(t *testing.T) {
			err := runChildLookupProbe(t, "61.0", route, `
List<Account> rows = Database.query('SELECT Id, (SELECT Id, toLabel(StageName) aCcOuNtId FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE');
Opportunity child = rows[0].Opportunities[0];
child.Description = 'Changed';
Database.SaveResult result = Database.update(child, false);
System.assertEquals(false, result.isSuccess());
System.assertEquals(StatusCode.INVALID_FIELD_FOR_INSERT_UPDATE, result.getErrors()[0].getStatusCode());
System.assertEquals(new List<String>{'aCcOuNtId'}, result.getErrors()[0].getFields());
System.assertEquals(null, [SELECT Description FROM Opportunity WHERE Id=:child.Id].Description);
`)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
