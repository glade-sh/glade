// Shared setup for the denied child lookup probes. Synthetic names only.
@IsTest
public without sharing class CLProbeUtil {
 public static Id signalParent;
 public static String signalKind;
 public static String signalObs;
 public static void makeUsers(){
  Profile p=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' LIMIT 1];
  List<User> us=new List<User>();
  for(String ln:new List<String>{'CLReaderUser','CLLookupUser'}){
   us.add(new User(Alias=ln.left(5),LastName=ln,Email='reader@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=p.Id,Username=ln.toLowerCase()+'.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid'));
  }
  insert us;
  Map<String,Id> ps=new Map<String,Id>();
  for(PermissionSet s:[SELECT Id,Name FROM PermissionSet WHERE Name IN ('CLReader','CLLookupReader','CLSignalWriter')])ps.put(s.Name,s.Id);
  insert new List<PermissionSetAssignment>{
   new PermissionSetAssignment(AssigneeId=us[0].Id,PermissionSetId=ps.get('CLReader')),
   new PermissionSetAssignment(AssigneeId=us[0].Id,PermissionSetId=ps.get('CLSignalWriter')),
   new PermissionSetAssignment(AssigneeId=us[1].Id,PermissionSetId=ps.get('CLReader')),
   new PermissionSetAssignment(AssigneeId=us[1].Id,PermissionSetId=ps.get('CLLookupReader'))};
 }
 // CLReader only: object read, no read on CLChild__c.Parent__c or CLAcctChild__c.Account__c.
 public static User reader(){return [SELECT Id FROM User WHERE LastName='CLReaderUser' LIMIT 1];}
 // CLReader plus CLLookupReader: the child lookups are readable.
 public static User lookupReader(){return [SELECT Id FROM User WHERE LastName='CLLookupUser' LIMIT 1];}
 // Reader-owned parent, one admin-owned (hidden) child, and `visible` reader-owned children.
 public static CLParent__c seed(User r,Integer visible){
  CLParent__c p=new CLParent__c(Name='p',OwnerId=r.Id);insert p;
  List<CLChild__c> kids=new List<CLChild__c>{new CLChild__c(Name='hidden',Parent__c=p.Id,OwnerId=UserInfo.getUserId())};
  for(Integer i=0;i<visible;i++)kids.add(new CLChild__c(Name='visible'+i,Parent__c=p.Id,OwnerId=r.Id));
  insert as system kids;return p;
 }
 public static String fmt(Exception e){
  Map<String,Set<String>> m=(e instanceof QueryException)?((QueryException)e).getInaccessibleFields():null;
  return e.getTypeName()+': '+e.getMessage().substringBefore(' in FROM')+' | '+String.valueOf(m);
 }
 public static void check(String expected,String o){
  System.debug('OBS '+o);
  System.assertEquals(expected,o,'OBS '+o);
 }
}
