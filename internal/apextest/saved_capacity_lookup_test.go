package apextest

import (
	"testing"
)

func TestSavedCapacityRouteBoundary(t *testing.T) {
	const outside = `SObject row=WorkCapacityUsage.SObjectType.newSObject();
System.assertEquals(null,row.put('ServiceTerritoryId',null));
List<SObject> rows=new List<SObject>{row};
try { insert rows; } catch (DmlException e) {
 System.assertNotEquals('FIELD_INTEGRITY_EXCEPTION', String.valueOf(e.getDmlStatusCode(0)),e.getMessage());
}`
	checkLookupBoundary(t, "68.0", plainLookupOrg, "(SeeAllData=true)", outside)
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", "System.runAs(new User(Id=UserInfo.getUserId())){"+outside+"}")
}
