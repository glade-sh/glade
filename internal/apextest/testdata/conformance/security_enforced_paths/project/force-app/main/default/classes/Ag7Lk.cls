@IsTest(SeeAllData=false)
private without sharing class Ag7Lk {

 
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
 // Each entry is object:path. Every form of it is queried through Database.query.
 private static final List<String> PATHS=new List<String>{
  'V35IaK__c:KText__c','V35IaK__c:KExt__c','V35IaK__c:KNum__c','V35IaK__c:KInt__c',
  'V35IaK__c:KCur__c','V35IaK__c:KPct__c','V35IaK__c:KDate__c','V35IaK__c:KDt__c',
  'V35IaK__c:KTime__c','V35IaK__c:KAuto__c','V35IaK__c:KReq__c','V35IaK__c:KEmail__c',
  'V35IaK__c:KUrl__c','V35IaK__c:KPhone__c','V35IaK__c:KChk__c','V35IaK__c:KArea__c',
  'V35IaK__c:KLong__c','V35IaK__c:KFt__c','V35IaK__c:KFn__c','V35IaK__c:KPick__c',
  'V35IaK__c:KAcc__c','V35IaK__c:Name','V35IaN__c:Name','V35IaK__c:KAcc__r.Name',
  'V35IaK__c:KAcc__r.V35IaText__c','V35IaT__mdt:MText__c','V35IaT__mdt:MNum__c','V35IaT__mdt:MDate__c',
  'V35IaT__mdt:MPick__c','V35IaT__mdt:MArea__c','V35IaT__mdt:DeveloperName','V35IaT__mdt:MasterLabel',
  'V35IaL__c:KText__c','V35IaL__c:KNum__c','V35IaL__c:KDate__c','V35IaL__c:Name',
  'V35IaH__c:KText__c','V35IaH__c:KNum__c','V35IaH__c:Name','Account:V35IaText__c',
  'Account:V35IaNum__c','Account:Name','Account:RecordType.Name','Account:AnnualRevenue',
  'Opportunity:Account.V35IaText__c','User:Name','User:Profile.Name','V35Ia__c:Parent__r.Name'
 };
 private static void ask(List<String> o,String k,String q){try{List<SObject> r=Database.query(q);o.add(k+'=ok'+' '+r.size());}catch(Exception e){o.add(k+'='+obs(e));}}
 private static void go(Integer start){
  List<String> o=new List<String>();
  for(Integer i=start;i<start+5&&i<PATHS.size();i++){
   List<String> x=PATHS[i].split(':');String b=x[0]+'.'+x[1]+' ',f=x[1],s=x[0];
   ask(o,b+'none','SELECT Id, toLabel('+f+') f FROM '+s+' LIMIT 1');
   ask(o,b+'system','SELECT Id, toLabel('+f+') f FROM '+s+' WITH SYSTEM_MODE LIMIT 1');
   ask(o,b+'user','SELECT Id, toLabel('+f+') f FROM '+s+' WITH USER_MODE LIMIT 1');
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void nor000(){go(0);}
 @IsTest static void nor001(){go(5);}
 @IsTest static void nor002(){go(10);}
 @IsTest static void nor003(){go(15);}
 @IsTest static void nor004(){go(20);}
 @IsTest static void nor005(){go(25);}
 @IsTest static void nor006(){go(30);}
 @IsTest static void nor007(){go(35);}
 @IsTest static void nor008(){go(40);}
 @IsTest static void nor009(){go(45);}
 @IsTest static void std000(){System.runAs(stdu()){go(0);}}
 @IsTest static void std001(){System.runAs(stdu()){go(5);}}
 @IsTest static void std002(){System.runAs(stdu()){go(10);}}
 @IsTest static void std003(){System.runAs(stdu()){go(15);}}
 @IsTest static void std004(){System.runAs(stdu()){go(20);}}
 @IsTest static void std005(){System.runAs(stdu()){go(25);}}
 @IsTest static void std006(){System.runAs(stdu()){go(30);}}
 @IsTest static void std007(){System.runAs(stdu()){go(35);}}
 @IsTest static void std008(){System.runAs(stdu()){go(40);}}
 @IsTest static void std009(){System.runAs(stdu()){go(45);}}
}
