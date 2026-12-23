package apextest

import (
	"testing"
)

// The insert error does not depend on the test's data access or user.
//
// NATIVE L2Bnd internal/apextest/testdata/conformance/insert_related_records/org.tsv part 6
func TestSavedMetricsRouteBoundary(t *testing.T) {
	const outside = `List<SObject> rows=new List<SObject>{OrgMetric.SObjectType.newSObject(null,true)};
try { insert rows; System.assert(false); } catch(DmlException e){System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY',String.valueOf(e.getDmlStatusCode(0)));}`
	checkLookupBoundary(t, "68.0", plainLookupOrg, "(SeeAllData=true)", outside)
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", "System.runAs(new User(Id=UserInfo.getUserId())){"+outside+"}")
}
