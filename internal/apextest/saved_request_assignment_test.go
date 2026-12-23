package apextest

import (
	"testing"
)

// NATIVE request-info-parent internal/apextest/testdata/conformance/historical_lookup_debug/request-info-parent/org.tsv:6 saved 68.0
// A null input is assigned by name. No row reads it back dynamically, so the
// read keeps the merge-base rejection on the row and on a clone (R7).
func TestSavedDevopsRequestInfoAssignment(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
  SObject row = DevopsRequestInfo.SObjectType.newSObject();
  row.put('parentrequestinfoid',null);
  for(SObject item:new List<SObject>{row,row.clone()}){
    try{item.get('ParentRequestInfoId');System.assert(false);}catch(SObjectException e){}
  }
 `)
}
func TestSavedDevopsRequestInfoAssignmentBoundary(t *testing.T) {
	const negative = `
  SObject row = DevopsRequestInfo.SObjectType.newSObject();
  try{row.put('ParentRequestInfoId',null);System.assert(false);}catch(SObjectException e){System.assert(e.getMessage().contains('Invalid field'),e.getMessage());}
 `
	checkLookupBoundary(t, "64.0", plainLookupOrg, "", negative)
	checkLookupBoundary(t, "68.0", plainLookupOrg, "(SeeAllData=true)", negative)
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", "System.runAs(new User(Id=UserInfo.getUserId())){"+negative+"}")
}
