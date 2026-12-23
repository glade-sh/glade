@IsTest(SeeAllData=false)
private without sharing class Ag7Px {


 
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
 // Polymorphic relationships that Salesforce answers. Each entry is object:path.
 private static final List<String> PATHS=new List<String>{
  'GroupMember:UserOrGroup.Name','GroupMember:UserOrGroup.Type','GroupMember:UserOrGroup.Id',
  'ListEmailIndividualRecipient:Recipient.Name','FlowRecordRelation:RelatedRecord.Name','AIRecordInsight:Target.Name',
  'AIInsightValue:SobjectLookupValue.Name'
 };
 private static void clauses(List<String> o,Integer i){
  List<String> x=PATHS[i].split(':');String b=x[0]+'.'+x[1]+' ',f=x[1],s=x[0];
  ask(o,b+'sel','SELECT Id, '+f+' FROM '+s+' WITH SECURITY_ENFORCED LIMIT 1');
  ask(o,b+'whr','SELECT Id FROM '+s+' WHERE '+f+' != null WITH SECURITY_ENFORCED LIMIT 1');
  ask(o,b+'ord','SELECT Id FROM '+s+' WITH SECURITY_ENFORCED ORDER BY '+f+' LIMIT 1');
 }
 private static void groups(List<String> o,Integer i){
  List<String> x=PATHS[i].split(':');String b=x[0]+'.'+x[1]+' ',f=x[1],s=x[0];
  ask(o,b+'grp','SELECT COUNT(Id) t FROM '+s+' WITH SECURITY_ENFORCED GROUP BY '+f+' LIMIT 1');
  if(!f.endsWith('Id')&&!f.endsWith('IsActive'))ask(o,b+'max','SELECT MAX('+f+') t FROM '+s+' WITH SECURITY_ENFORCED');
 }
 private static void done(List<String> o){System.assert(false,'CAPTURE\n'+String.join(o,'\n'));}
 private static void one(Integer i){List<String> o=new List<String>();clauses(o,i);done(o);}
 private static void group1(Integer i){List<String> o=new List<String>();groups(o,i);done(o);}
 @IsTest static void norC00(){one(0);}
 @IsTest static void norG00(){group1(0);}
 @IsTest static void norC01(){one(1);}
 @IsTest static void norG01(){group1(1);}
 @IsTest static void norC02(){one(2);}
 @IsTest static void norG02(){group1(2);}
 @IsTest static void norC03(){one(3);}
 @IsTest static void norG03(){group1(3);}
 @IsTest static void norC04(){one(4);}
 @IsTest static void norG04(){group1(4);}
 @IsTest static void norC05(){one(5);}
 @IsTest static void norG05(){group1(5);}
 @IsTest static void norC06(){one(6);}
 @IsTest static void norG06(){group1(6);}
 @IsTest static void adaC00(){System.runAs(new User(Id=UserInfo.getUserId())){one(0);}}
 @IsTest static void adaG00(){System.runAs(new User(Id=UserInfo.getUserId())){group1(0);}}
 @IsTest static void adaC01(){System.runAs(new User(Id=UserInfo.getUserId())){one(1);}}
 @IsTest static void adaG01(){System.runAs(new User(Id=UserInfo.getUserId())){group1(1);}}
 @IsTest static void adaC02(){System.runAs(new User(Id=UserInfo.getUserId())){one(2);}}
 @IsTest static void adaG02(){System.runAs(new User(Id=UserInfo.getUserId())){group1(2);}}
 @IsTest static void adaC03(){System.runAs(new User(Id=UserInfo.getUserId())){one(3);}}
 @IsTest static void adaG03(){System.runAs(new User(Id=UserInfo.getUserId())){group1(3);}}
 @IsTest static void adaC04(){System.runAs(new User(Id=UserInfo.getUserId())){one(4);}}
 @IsTest static void adaG04(){System.runAs(new User(Id=UserInfo.getUserId())){group1(4);}}
 @IsTest static void adaC05(){System.runAs(new User(Id=UserInfo.getUserId())){one(5);}}
 @IsTest static void adaG05(){System.runAs(new User(Id=UserInfo.getUserId())){group1(5);}}
 @IsTest static void adaC06(){System.runAs(new User(Id=UserInfo.getUserId())){one(6);}}
 @IsTest static void adaG06(){System.runAs(new User(Id=UserInfo.getUserId())){group1(6);}}
 @IsTest static void stdC00(){System.runAs(stdu()){one(0);}}
 @IsTest static void stdG00(){System.runAs(stdu()){group1(0);}}
 @IsTest static void stdC01(){System.runAs(stdu()){one(1);}}
 @IsTest static void stdG01(){System.runAs(stdu()){group1(1);}}
 @IsTest static void stdC02(){System.runAs(stdu()){one(2);}}
 @IsTest static void stdG02(){System.runAs(stdu()){group1(2);}}
 @IsTest static void stdC03(){System.runAs(stdu()){one(3);}}
 @IsTest static void stdG03(){System.runAs(stdu()){group1(3);}}
 @IsTest static void stdC04(){System.runAs(stdu()){one(4);}}
 @IsTest static void stdG04(){System.runAs(stdu()){group1(4);}}
 @IsTest static void stdC05(){System.runAs(stdu()){one(5);}}
 @IsTest static void stdG05(){System.runAs(stdu()){group1(5);}}
 @IsTest static void stdC06(){System.runAs(stdu()){one(6);}}
 @IsTest static void stdG06(){System.runAs(stdu()){group1(6);}}
 @IsTest static void rasC00(){System.runAs(reader()){one(0);}}
 @IsTest static void rasG00(){System.runAs(reader()){group1(0);}}
 @IsTest static void rasC01(){System.runAs(reader()){one(1);}}
 @IsTest static void rasG01(){System.runAs(reader()){group1(1);}}
 @IsTest static void rasC02(){System.runAs(reader()){one(2);}}
 @IsTest static void rasG02(){System.runAs(reader()){group1(2);}}
 @IsTest static void rasC03(){System.runAs(reader()){one(3);}}
 @IsTest static void rasG03(){System.runAs(reader()){group1(3);}}
 @IsTest static void rasC04(){System.runAs(reader()){one(4);}}
 @IsTest static void rasG04(){System.runAs(reader()){group1(4);}}
 @IsTest static void rasC05(){System.runAs(reader()){one(5);}}
 @IsTest static void rasG05(){System.runAs(reader()){group1(5);}}
 @IsTest static void rasC06(){System.runAs(reader()){one(6);}}
 @IsTest static void rasG06(){System.runAs(reader()){group1(6);}}
}
