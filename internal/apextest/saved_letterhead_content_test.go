package apextest

import (
	"testing"
)

func TestSavedLetterheadContent(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		checkLookupBoundary(t, api, plainLookupOrg, "", `
  for(String content:new List<String>{'','LetterheadHeader','LetterheadFooter'}){
   SObject row=EnhancedLetterhead.SObjectType.newSObject(null,true);
   row.put('Name','Header '+content);
   if(content!='') row.put(content,'Text');
   Database.SaveResult sr=Database.insert(row,false);
   System.assertEquals(content!='',sr.isSuccess(),String.valueOf(sr.getErrors()));
   if(content==''){
    System.assertEquals('FIELD_INTEGRITY_EXCEPTION',String.valueOf(sr.getErrors()[0].getStatusCode()));
    System.assertEquals(0,sr.getErrors()[0].getFields().size());
   }
  }
  insert new EnhancedLetterhead(Name='Plain');
 `)
	}
}
