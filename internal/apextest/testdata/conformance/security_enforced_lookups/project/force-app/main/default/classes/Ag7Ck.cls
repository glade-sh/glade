@IsTest(SeeAllData=false)
private without sharing class Ag7Ck {


 
 private static String obs(Exception e){
  List<String> ls=e.getMessage().trim().split('\n');String m=ls[ls.size()-1];
  if(m.contains('. If you'))m=m.substringBefore('. If you');
  String x=e.getTypeName().removeStart('System.')+'|'+m;
  if(e instanceof QueryException){
   Map<String,Set<String>> im=((QueryException)e).getInaccessibleFields();
   if(im!=null){List<String> ks=new List<String>(im.keySet());ks.sort();x+='|';
    for(String k:ks){List<String> fs=new List<String>(im.get(k));fs.sort();x+=k+':'+String.join(fs,',')+';';}}
  }
  return x;
 }
 private static String rowsOf(List<SObject> r){
  String x='ok '+r.size();
  if(!r.isEmpty()&&r[0] instanceof AggregateResult){Map<String,Object> p=r[0].getPopulatedFieldsAsMap();List<String> ks=new List<String>(p.keySet());ks.sort();for(String k:ks)x+=' '+k+'='+p.get(k);}
  return x;
 }
 private static User reader(){List<User> us=[SELECT Id FROM User WHERE LastName='V35IaReader' WITH SYSTEM_MODE];System.assertEquals(1,us.size(),'fixture unique reader');return us[0];}
 private static Id ia(){return [SELECT Id FROM V35Ia__c WHERE Name='ia1' WITH SYSTEM_MODE].Id;}
 private static Id acct(){return [SELECT Id FROM Account WHERE Name='v35ia child' WITH SYSTEM_MODE].Id;}
 private static Id opp(){return [SELECT Id FROM Opportunity WHERE Name='v35ia opp' WITH SYSTEM_MODE].Id;}
 private static Id task(){return [SELECT Id FROM Task WHERE Subject='v35ia task' WITH SYSTEM_MODE].Id;}
 @TestSetup static void setup(){
  System.runAs(new User(Id=UserInfo.getUserId())){
   Profile pr=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' WITH SYSTEM_MODE];
   User u=new User(Alias='v35ia',LastName='V35IaReader',Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=pr.Id,Username='v35iareader.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid');insert as system u;
   PermissionSet ps=[SELECT Id FROM PermissionSet WHERE Name='V35IaReader' WITH SYSTEM_MODE];insert as system new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=ps.Id);
  }
  System.runAs(new User(Id=UserInfo.getUserId())){
   Profile sp=[SELECT Id FROM Profile WHERE Name='Standard User' WITH SYSTEM_MODE];
   insert as system new User(Alias='v35st',LastName='V35IaStd',Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=sp.Id,Username='v35iastd.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid');
  }
  V35IaP__c p=new V35IaP__c(Name='p1',POk__c='a',PD1__c='b',PD2__c='c',Must__c='m');insert as system p;insert as system new V35IaM__c(Name='m1',Master__c=p.Id);
  V35IaX__c x=new V35IaX__c(Name='x1',XOk__c='a',XD__c='b');insert as system x;
  V35Ia__c r=new V35Ia__c(Name='ia1',Ok1__c='a',Ok2__c='b',Ok3__c='c',D1__c='d1',D2__c='d2',D3__c='d3',D4__c='d4',D5__c='d5',OkNum__c=1,DNum__c=2,OkDate__c=Date.today(),DDate__c=Date.today(),Parent__c=p.Id,DParent__c=p.Id,XRef__c=x.Id);insert as system r;
  insert as system new V35IaC__c(Name='c1',Ia__c=r.Id,COk__c='a',CD1__c='b',CD2__c='c');
  Account top=new Account(Name='v35ia top',AnnualRevenue=10);insert as system top;
  Account mid=new Account(Name='v35ia mid',AnnualRevenue=10,ParentId=top.Id);insert as system mid;
  Account a=new Account(Name='v35ia child',AccountNumber='n',AnnualRevenue=10,Description='d',Phone='1',ParentId=mid.Id);insert as system a;
  Opportunity op=new Opportunity(Name='v35ia opp',StageName='Prospecting',CloseDate=Date.today(),Amount=5,NextStep='n',LeadSource='Web',Description='d',AccountId=a.Id);insert as system op;
  insert as system new Task(Subject='v35ia task',Description='d',WhatId=a.Id,OwnerId=reader().Id);
 }
 private static User stdu(){return [SELECT Id FROM User WHERE LastName='V35IaStd' WITH SYSTEM_MODE];}
 private static final List<String> QUERIES=new List<String>{
  'child lookup_id|SELECT Id, (SELECT Id, DParent__r.Id FROM DParent__r) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child lookup_name|SELECT Id, (SELECT Id, DParent__r.Name FROM DParent__r) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child lookup_whr|SELECT Id, (SELECT Id FROM Parent__r WHERE Parent__r.Name != null) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child lookup_whr2|SELECT Id, (SELECT Id FROM DParent__r WHERE DParent__r.Name != null) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child lookup_ord|SELECT Id, (SELECT Id FROM DParent__r ORDER BY DParent__r.Name) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child open_ord|SELECT Id, (SELECT Id FROM Parent__r ORDER BY Parent__r.Name) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child field_whr|SELECT Id, (SELECT Id FROM Parent__r WHERE D1__c != null) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child field_ord|SELECT Id, (SELECT Id FROM Parent__r ORDER BY D1__c) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child hidden_parent_field|SELECT Id, (SELECT Id, Parent__r.PD1__c FROM Parent__r) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'child rt_id|SELECT Id, (SELECT Id, RecordTypeId FROM Contacts) FROM Account WITH SECURITY_ENFORCED',
  'child rt_name|SELECT Id, (SELECT Id, RecordType.Name FROM Contacts) FROM Account WITH SECURITY_ENFORCED',
  'child owner_user|SELECT Id, (SELECT Id, Owner.Username FROM Contacts) FROM Account WITH SECURITY_ENFORCED',
  'child owner_whr|SELECT Id, (SELECT Id FROM Contacts WHERE Owner.Secret__c != null) FROM Account WITH SECURITY_ENFORCED',
  'child owner_ord|SELECT Id, (SELECT Id FROM Contacts ORDER BY Owner.Profile.Name) FROM Account WITH SECURITY_ENFORCED',
  'near contacts|SELECT Id, (SELECT Id FROM Contacts) FROM Account WITH SECURITY_ENFORCED',
  'near opps|SELECT Id, (SELECT Id FROM Opportunities) FROM Account WITH SECURITY_ENFORCED',
  'near cases|SELECT Id, (SELECT Id FROM Cases) FROM Account WITH SECURITY_ENFORCED',
  'near contactcases|SELECT Id, (SELECT Id FROM Cases) FROM Contact WITH SECURITY_ENFORCED',
  'near childaccounts|SELECT Id, (SELECT Id FROM ChildAccounts) FROM Account WITH SECURITY_ENFORCED',
  'near accounttasks|SELECT Id, (SELECT Id FROM Tasks) FROM Account WITH SECURITY_ENFORCED',
  'near contacttasks|SELECT Id, (SELECT Id FROM Tasks) FROM Contact WITH SECURITY_ENFORCED',
  'near opproles|SELECT Id, (SELECT Id FROM OpportunityContactRoles) FROM Opportunity WITH SECURITY_ENFORCED',
  'near casecomments|SELECT Id, (SELECT Id FROM CaseComments) FROM Case WITH SECURITY_ENFORCED',
  'near details|SELECT Id, (SELECT Id FROM Details) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'near kids|SELECT Id, (SELECT Id FROM Kids__r) FROM V35Ia__c WITH SECURITY_ENFORCED',
  'near parent|SELECT Id, (SELECT Id FROM Parent__r) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'near dparent|SELECT Id, (SELECT Id FROM DParent__r) FROM V35IaP__c WITH SECURITY_ENFORCED',
  'near ownedopps|SELECT Id, (SELECT Id FROM Opportunities) FROM Contact WITH SECURITY_ENFORCED'
 };
 private static void go(){
  List<String> o=new List<String>();
  for(String s:QUERIES){
   String k=s.substringBefore('|');
   try{Database.query(s.substringAfter('|'));o.add(k+'=ok');}catch(Exception e){o.add(k+'='+obs(e));}
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void norQ000(){go();}
 @IsTest static void adaQ000(){System.runAs(new User(Id=UserInfo.getUserId())){go();}}
 @IsTest static void stdQ000(){System.runAs(stdu()){go();}}
 @IsTest static void rasQ000(){System.runAs(reader()){go();}}
}
