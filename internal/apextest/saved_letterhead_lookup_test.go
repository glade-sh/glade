package apextest

import (
	"testing"
)

func TestSavedLetterheadRouteBoundary(t *testing.T) {
	const outside = `
 static void writeLetterhead(){
 SObject row=Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null,true);
row.put('Name','Ordinary');
Database.SaveResult r=Database.insert(row,false);
System.assert(r.isSuccess(),String.valueOf(r.getErrors()));
}
`
	checkLookupBoundary(t, "68.0", plainLookupOrg, "(SeeAllData=true)", "writeLetterhead();", outside)
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", "System.runAs(new User(Id=UserInfo.getUserId())){ writeLetterhead(); }", outside)
}
