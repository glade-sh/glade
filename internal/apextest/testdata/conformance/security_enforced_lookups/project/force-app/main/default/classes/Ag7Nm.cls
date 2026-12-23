@IsTest(SeeAllData=false)
private without sharing class Ag7Nm {


 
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
 private static void ask(List<String> o,String k,String q){try{if(q.startsWith('SELECT COUNT() '))Database.countQuery(q);else Database.query(q);o.add(k+'=ok');}catch(Exception e){o.add(k+'='+obs(e));}}
 // A new user of the profile, without a permission set.
 private static User fresh(String profile,String n){
  User u;
  System.runAs(new User(Id=UserInfo.getUserId())){
   Profile p=[SELECT Id FROM Profile WHERE Name=:profile WITH SYSTEM_MODE];
   u=new User(Alias=n,LastName=n,Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=p.Id,Username=n+'.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid');
   insert as system u;
  }
  return u;
 }
 // Fields of a user or queue owner, which is the entity Name.
 private static final List<String> LEAVES=new List<String>{
  'CompanyName','Division','Street','City',
  'State','PostalCode','Country','MobilePhone',
  'Fax','Extension','ManagerId','ContactId',
  'AccountId','EmployeeNumber','TimeZoneSidKey','LocaleSidKey',
  'LanguageLocaleKey','LastLoginDate','CreatedDate','CreatedById',
  'LastModifiedDate','LastModifiedById','SystemModstamp','FederationIdentifier',
  'CommunityNickname','AboutMe','SmallPhotoUrl','FullPhotoUrl',
  'UserType','IsPortalEnabled','RecordTypeId','DelegatedApproverId',
  'CallCenterId','EmailEncodingKey','NameOrAlias','DeveloperName',
  'RelatedId','OwnerId','QueueRoutingConfigId','IsDeleted',
  'NoSuchField','Profile.Id','Profile.UserLicense.Name','UserRole.DeveloperName',
  'Manager.Name','Contact.Name','CreatedBy.Name','RecordType.Name',
  'NoSuch.Name','Nope__r.Name'
 };
 private static void go(Integer start){
  List<String> o=new List<String>();
  for(Integer i=start;i<start+10&&i<LEAVES.size();i++){
   String f='Owner.'+LEAVES[i],b='V35Ia__c.'+f+' ';
   ask(o,b+'sel','SELECT Id, '+f+' FROM V35Ia__c WITH SECURITY_ENFORCED LIMIT 1');
   ask(o,b+'whr','SELECT Id FROM V35Ia__c WHERE '+f+' != null WITH SECURITY_ENFORCED LIMIT 1');
   ask(o,b+'ord','SELECT Id FROM V35Ia__c WITH SECURITY_ENFORCED ORDER BY '+f+' LIMIT 1');
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void norN00(){go(0);}
 @IsTest static void norN10(){go(10);}
 @IsTest static void norN20(){go(20);}
 @IsTest static void norN30(){go(30);}
 @IsTest static void norN40(){go(40);}
 @IsTest static void adaN00(){System.runAs(new User(Id=UserInfo.getUserId())){go(0);}}
 @IsTest static void adaN10(){System.runAs(new User(Id=UserInfo.getUserId())){go(10);}}
 @IsTest static void adaN20(){System.runAs(new User(Id=UserInfo.getUserId())){go(20);}}
 @IsTest static void adaN30(){System.runAs(new User(Id=UserInfo.getUserId())){go(30);}}
 @IsTest static void adaN40(){System.runAs(new User(Id=UserInfo.getUserId())){go(40);}}
 @IsTest static void stdN00(){System.runAs(stdu()){go(0);}}
 @IsTest static void stdN10(){System.runAs(stdu()){go(10);}}
 @IsTest static void stdN20(){System.runAs(stdu()){go(20);}}
 @IsTest static void stdN30(){System.runAs(stdu()){go(30);}}
 @IsTest static void stdN40(){System.runAs(stdu()){go(40);}}
 @IsTest static void rasN00(){System.runAs(reader()){go(0);}}
 @IsTest static void rasN10(){System.runAs(reader()){go(10);}}
 @IsTest static void rasN20(){System.runAs(reader()){go(20);}}
 @IsTest static void rasN30(){System.runAs(reader()){go(30);}}
 @IsTest static void rasN40(){System.runAs(reader()){go(40);}}
}
