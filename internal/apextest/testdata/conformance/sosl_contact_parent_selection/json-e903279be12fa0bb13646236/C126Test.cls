@IsTest private class C126Test { @IsTest static void observe(){
Account a=new Account(Name='Synthetic');insert a;Contact c=new Contact(LastName='Synthetic',AccountId=a.Id);insert c;Test.setFixedSearchResults(new Id[]{c.Id});
Map<String,Object> o=new Map<String,Object>();try{
List<List<SObject>> r=[FIND 'Synthetic' IN ALL FIELDS RETURNING Contact(Id, Account.Name)];o.put('groups',r.size());o.put('count',r[0].size());
}catch(Exception e){o.put('exceptionType',e.getTypeName());o.put('exceptionMessage',e.getMessage());}
System.assert(false,'C126_RESULT|C126SOSL_001|'+JSON.serialize(o));
}}