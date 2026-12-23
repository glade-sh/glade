// Predicate-value class: Id bind, null bind, String bind, quoted literal Id, literal null.
// Asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CLPredicateProbe {
 @TestSetup static void setupReader(){
  Profile p=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' LIMIT 1];
  User u=new User(Alias='clrd',LastName='CLReaderUser',Email='reader@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=p.Id,Username='clreader.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid');
  insert u;
  insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='CLReader' LIMIT 1].Id);
 }
 static User reader(){return [SELECT Id FROM User WHERE LastName='CLReaderUser' LIMIT 1];}
 // Reader-owned parent, one admin-owned (hidden) child, and `visible` reader-owned children.
 static CLParent__c seed(User r,Integer visible){
  CLParent__c p=new CLParent__c(Name='p',OwnerId=r.Id);insert p;
  List<CLChild__c> kids=new List<CLChild__c>{new CLChild__c(Name='hidden',Parent__c=p.Id,OwnerId=UserInfo.getUserId())};
  for(Integer i=0;i<visible;i++)kids.add(new CLChild__c(Name='visible'+i,Parent__c=p.Id,OwnerId=r.Id));
  insert as system kids;return p;
 }
 // HEAD value: the relationship diagnostic, with the denied lookup in getInaccessibleFields().
 // Merge base at APIs 50-61 and 68: the same diagnostic with an empty map.
 static void expectLookup(String obs,Map<String,Set<String>> got,String rel,String childObject,String field){
  System.debug('OBS '+obs+' | '+got);
  System.assert(obs.startsWith('Didn\'t understand relationship \''+rel+'\''),'OBS '+obs);
  System.assertEquals(new Set<String>{field},got==null?null:got.get(childObject),'OBS '+got);
 }
 @IsTest static void idBindControl(){
  User r=reader();
  CLParent__c p=seed(r,1);Id pid=p.Id;
  String obs='NO EXCEPTION';Map<String,Set<String>> got=null;
  System.runAs(r){
   try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); }catch(QueryException e){obs=e.getMessage();got=e.getInaccessibleFields();}
  }
  expectLookup(obs,got,'Kids__r','CLChild__c','Parent__c');
 }
 @IsTest static void nullBind(){
  User r=reader();
  CLParent__c p=seed(r,1);Id pid=p.Id;Id other=null;
  String obs='NO EXCEPTION';Map<String,Set<String>> got=null;
  System.runAs(r){
   try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:other WITH USER_MODE'); }catch(QueryException e){obs=e.getMessage();got=e.getInaccessibleFields();}
  }
  expectLookup(obs,got,'Kids__r','CLChild__c','Parent__c');
 }
 @IsTest static void stringBind(){
  User r=reader();
  CLParent__c p=seed(r,1);Id pid=p.Id;String other=String.valueOf(pid);
  String obs='NO EXCEPTION';Map<String,Set<String>> got=null;
  System.runAs(r){
   try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:other WITH USER_MODE'); }catch(QueryException e){obs=e.getMessage();got=e.getInaccessibleFields();}
  }
  expectLookup(obs,got,'Kids__r','CLChild__c','Parent__c');
 }
 @IsTest static void literalId(){
  User r=reader();
  CLParent__c p=seed(r,1);Id pid=p.Id;
  String obs='NO EXCEPTION';Map<String,Set<String>> got=null;
  System.runAs(r){
   try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=\''+pid+'\' WITH USER_MODE'); }catch(QueryException e){obs=e.getMessage();got=e.getInaccessibleFields();}
  }
  expectLookup(obs,got,'Kids__r','CLChild__c','Parent__c');
 }
 @IsTest static void literalNull(){
  User r=reader();
  CLParent__c p=seed(r,1);Id pid=p.Id;
  String obs='NO EXCEPTION';Map<String,Set<String>> got=null;
  System.runAs(r){
   try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=null WITH USER_MODE'); }catch(QueryException e){obs=e.getMessage();got=e.getInaccessibleFields();}
  }
  expectLookup(obs,got,'Kids__r','CLChild__c','Parent__c');
 }
}
