@IsTest(SeeAllData=false)
private without sharing class Ag7Ow {


 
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
 // Each entry is object:path. The first 15 are record type paths.
 private static final List<String> PATHS=new List<String>{
  'Lead:RecordType.Name','Lead:RecordType.DeveloperName','Lead:RecordType.Id','Task:RecordType.Name',
  'Task:RecordType.DeveloperName','Task:RecordType.Id','Product2:RecordType.Name','Product2:RecordType.DeveloperName',
  'Product2:RecordType.Id','Account:RecordType.Name','Account:RecordType.DeveloperName','Account:RecordType.Id',
  'V35IaR__c:RecordType.Name','V35IaR__c:RecordType.DeveloperName','V35IaR__c:RecordType.Id','V35Ia__c:Owner.Id',
  'V35Ia__c:Owner.Name','V35Ia__c:Owner.Type','V35Ia__c:Owner.Email','V35Ia__c:Owner.Secret__c',
  'V35Ia__c:Owner.Open__c','V35Ia__c:Owner.Alias','V35Ia__c:Owner.FirstName','V35Ia__c:Owner.LastName',
  'V35Ia__c:Owner.Username','V35Ia__c:Owner.IsActive','V35Ia__c:Owner.Title','V35Ia__c:Owner.Phone',
  'V35Ia__c:Owner.Department','V35Ia__c:Owner.ProfileId','V35Ia__c:Owner.UserRoleId','V35Ia__c:Owner.Profile.Name',
  'V35Ia__c:Owner.UserRole.Name','Task:Owner.Secret__c','Task:Owner.Open__c','Task:Owner.Username',
  'Case:Owner.Secret__c','Case:Owner.Open__c','Lead:Owner.Secret__c','Account:Owner.Secret__c',
  'Account:Owner.Open__c','Account:Owner.Username','V35Ia__c:CreatedBy.Secret__c','V35Ia__c:CreatedBy.Open__c',
  'V35Ia__c:LastModifiedBy.Secret__c','V35Ia__c:Parent__r.Owner.Secret__c','V35Ia__c:Parent__r.Owner.Open__c','Opportunity:Account.Owner.Secret__c',
  'Dashboard:Folder.Name','Dashboard:Folder.DeveloperName','EmailTemplate:Folder.Name','EmailTemplate:Folder.DeveloperName',
  'Document:Folder.Name','Document:Folder.Type','Report:Owner.Name','ProcessInstanceStep:Actor.Name',
  'ProcessInstanceStep:OriginalActor.Name','ProcessInstanceStep:Actor.Type','ProcessInstanceWorkitem:Actor.Name','ProcessInstanceWorkitem:OriginalActor.Name',
  'ProcessInstance:TargetObject.Name','Group:Related.Name','Group:Owner.Name','AccountShare:UserOrGroup.Name',
  'FeedItem:Parent.Name','Note:Parent.Name','TopicAssignment:Entity.Name','EventRelation:Relation.Name',
  'TaskRelation:Relation.Name','EntitySubscription:Parent.Name','ContentDocumentLink:LinkedEntity.Name'
 };
 private static void readable(List<String> o,Integer i){
  String s=PATHS[i].split(':')[0];
  if(PATHS[i].endsWith('RecordType.Id')){Schema.DescribeFieldResult d=Schema.getGlobalDescribe().get(s).getDescribe().fields.getMap().get('RecordTypeId').getDescribe();o.add(s+'.RecordTypeId isAccessible='+d.isAccessible());o.add(s+'.RecordTypeId isPermissionable='+d.isPermissionable());}
 }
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
 private static void recordTypes(Integer start){
  List<String> o=new List<String>();
  for(Integer i=start;i<start+3;i++){
   readable(o,i);clauses(o,i);groups(o,i);
   List<String> x=PATHS[i].split(':');
   if(x[1]=='RecordType.DeveloperName'){
    String b=x[0]+'.'+x[1]+' ',w=x[0]+' WHERE RecordType.DeveloperName=\'V35IaRt\' WITH SECURITY_ENFORCED';
    ask(o,b+'eq','SELECT Id FROM '+w);ask(o,b+'count','SELECT COUNT() FROM '+w);
   }
  }
  done(o);
 }
 private static void one(Integer i){List<String> o=new List<String>();clauses(o,i);done(o);}
 private static void group1(Integer i){List<String> o=new List<String>();groups(o,i);done(o);}
 @IsTest static void norR00(){recordTypes(0);}
 @IsTest static void norR03(){recordTypes(3);}
 @IsTest static void norR06(){recordTypes(6);}
 @IsTest static void norR09(){recordTypes(9);}
 @IsTest static void norR12(){recordTypes(12);}
 @IsTest static void adaR00(){System.runAs(new User(Id=UserInfo.getUserId())){recordTypes(0);}}
 @IsTest static void adaR03(){System.runAs(new User(Id=UserInfo.getUserId())){recordTypes(3);}}
 @IsTest static void adaR06(){System.runAs(new User(Id=UserInfo.getUserId())){recordTypes(6);}}
 @IsTest static void adaR09(){System.runAs(new User(Id=UserInfo.getUserId())){recordTypes(9);}}
 @IsTest static void adaR12(){System.runAs(new User(Id=UserInfo.getUserId())){recordTypes(12);}}
 @IsTest static void adnR00(){System.runAs(fresh('System Administrator','v35ad')){recordTypes(0);}}
 @IsTest static void adnR03(){System.runAs(fresh('System Administrator','v35ad')){recordTypes(3);}}
 @IsTest static void adnR06(){System.runAs(fresh('System Administrator','v35ad')){recordTypes(6);}}
 @IsTest static void adnR09(){System.runAs(fresh('System Administrator','v35ad')){recordTypes(9);}}
 @IsTest static void adnR12(){System.runAs(fresh('System Administrator','v35ad')){recordTypes(12);}}
 @IsTest static void stdR00(){System.runAs(stdu()){recordTypes(0);}}
 @IsTest static void stdR03(){System.runAs(stdu()){recordTypes(3);}}
 @IsTest static void stdR06(){System.runAs(stdu()){recordTypes(6);}}
 @IsTest static void stdR09(){System.runAs(stdu()){recordTypes(9);}}
 @IsTest static void stdR12(){System.runAs(stdu()){recordTypes(12);}}
 @IsTest static void rasR00(){System.runAs(reader()){recordTypes(0);}}
 @IsTest static void rasR03(){System.runAs(reader()){recordTypes(3);}}
 @IsTest static void rasR06(){System.runAs(reader()){recordTypes(6);}}
 @IsTest static void rasR09(){System.runAs(reader()){recordTypes(9);}}
 @IsTest static void rasR12(){System.runAs(reader()){recordTypes(12);}}
 @IsTest static void barR00(){System.runAs(fresh('Minimum Access - Salesforce','v35ba')){recordTypes(0);}}
 @IsTest static void barR03(){System.runAs(fresh('Minimum Access - Salesforce','v35ba')){recordTypes(3);}}
 @IsTest static void barR06(){System.runAs(fresh('Minimum Access - Salesforce','v35ba')){recordTypes(6);}}
 @IsTest static void barR09(){System.runAs(fresh('Minimum Access - Salesforce','v35ba')){recordTypes(9);}}
 @IsTest static void barR12(){System.runAs(fresh('Minimum Access - Salesforce','v35ba')){recordTypes(12);}}
 @IsTest static void norC15(){one(15);}
 @IsTest static void norG15(){group1(15);}
 @IsTest static void norC16(){one(16);}
 @IsTest static void norG16(){group1(16);}
 @IsTest static void norC17(){one(17);}
 @IsTest static void norG17(){group1(17);}
 @IsTest static void norC18(){one(18);}
 @IsTest static void norG18(){group1(18);}
 @IsTest static void norC19(){one(19);}
 @IsTest static void norG19(){group1(19);}
 @IsTest static void norC20(){one(20);}
 @IsTest static void norG20(){group1(20);}
 @IsTest static void norC21(){one(21);}
 @IsTest static void norG21(){group1(21);}
 @IsTest static void norC22(){one(22);}
 @IsTest static void norG22(){group1(22);}
 @IsTest static void norC23(){one(23);}
 @IsTest static void norG23(){group1(23);}
 @IsTest static void norC24(){one(24);}
 @IsTest static void norG24(){group1(24);}
 @IsTest static void norC25(){one(25);}
 @IsTest static void norG25(){group1(25);}
 @IsTest static void norC26(){one(26);}
 @IsTest static void norG26(){group1(26);}
 @IsTest static void norC27(){one(27);}
 @IsTest static void norG27(){group1(27);}
 @IsTest static void norC28(){one(28);}
 @IsTest static void norG28(){group1(28);}
 @IsTest static void norC29(){one(29);}
 @IsTest static void norG29(){group1(29);}
 @IsTest static void norC30(){one(30);}
 @IsTest static void norG30(){group1(30);}
 @IsTest static void norC31(){one(31);}
 @IsTest static void norG31(){group1(31);}
 @IsTest static void norC32(){one(32);}
 @IsTest static void norG32(){group1(32);}
 @IsTest static void norC33(){one(33);}
 @IsTest static void norG33(){group1(33);}
 @IsTest static void norC34(){one(34);}
 @IsTest static void norG34(){group1(34);}
 @IsTest static void norC35(){one(35);}
 @IsTest static void norG35(){group1(35);}
 @IsTest static void norC36(){one(36);}
 @IsTest static void norG36(){group1(36);}
 @IsTest static void norC37(){one(37);}
 @IsTest static void norG37(){group1(37);}
 @IsTest static void norC38(){one(38);}
 @IsTest static void norG38(){group1(38);}
 @IsTest static void norC39(){one(39);}
 @IsTest static void norG39(){group1(39);}
 @IsTest static void norC40(){one(40);}
 @IsTest static void norG40(){group1(40);}
 @IsTest static void norC41(){one(41);}
 @IsTest static void norG41(){group1(41);}
 @IsTest static void norC42(){one(42);}
 @IsTest static void norG42(){group1(42);}
 @IsTest static void norC43(){one(43);}
 @IsTest static void norG43(){group1(43);}
 @IsTest static void norC44(){one(44);}
 @IsTest static void norG44(){group1(44);}
 @IsTest static void norC45(){one(45);}
 @IsTest static void norG45(){group1(45);}
 @IsTest static void norC46(){one(46);}
 @IsTest static void norG46(){group1(46);}
 @IsTest static void norC47(){one(47);}
 @IsTest static void norG47(){group1(47);}
 @IsTest static void norC48(){one(48);}
 @IsTest static void norG48(){group1(48);}
 @IsTest static void norC49(){one(49);}
 @IsTest static void norG49(){group1(49);}
 @IsTest static void norC50(){one(50);}
 @IsTest static void norG50(){group1(50);}
 @IsTest static void norC51(){one(51);}
 @IsTest static void norG51(){group1(51);}
 @IsTest static void norC52(){one(52);}
 @IsTest static void norG52(){group1(52);}
 @IsTest static void norC53(){one(53);}
 @IsTest static void norG53(){group1(53);}
 @IsTest static void norC54(){one(54);}
 @IsTest static void norG54(){group1(54);}
 @IsTest static void norC55(){one(55);}
 @IsTest static void norG55(){group1(55);}
 @IsTest static void norC56(){one(56);}
 @IsTest static void norG56(){group1(56);}
 @IsTest static void norC57(){one(57);}
 @IsTest static void norG57(){group1(57);}
 @IsTest static void norC58(){one(58);}
 @IsTest static void norG58(){group1(58);}
 @IsTest static void norC59(){one(59);}
 @IsTest static void norG59(){group1(59);}
 @IsTest static void norC60(){one(60);}
 @IsTest static void norG60(){group1(60);}
 @IsTest static void norC61(){one(61);}
 @IsTest static void norG61(){group1(61);}
 @IsTest static void norC62(){one(62);}
 @IsTest static void norG62(){group1(62);}
 @IsTest static void norC63(){one(63);}
 @IsTest static void norG63(){group1(63);}
 @IsTest static void norC64(){one(64);}
 @IsTest static void norG64(){group1(64);}
 @IsTest static void norC65(){one(65);}
 @IsTest static void norG65(){group1(65);}
 @IsTest static void norC66(){one(66);}
 @IsTest static void norG66(){group1(66);}
 @IsTest static void norC67(){one(67);}
 @IsTest static void norG67(){group1(67);}
 @IsTest static void norC68(){one(68);}
 @IsTest static void norG68(){group1(68);}
 @IsTest static void norC69(){one(69);}
 @IsTest static void norG69(){group1(69);}
 @IsTest static void norC70(){one(70);}
 @IsTest static void norG70(){group1(70);}
 @IsTest static void adaC15(){System.runAs(new User(Id=UserInfo.getUserId())){one(15);}}
 @IsTest static void adaG15(){System.runAs(new User(Id=UserInfo.getUserId())){group1(15);}}
 @IsTest static void adaC16(){System.runAs(new User(Id=UserInfo.getUserId())){one(16);}}
 @IsTest static void adaG16(){System.runAs(new User(Id=UserInfo.getUserId())){group1(16);}}
 @IsTest static void adaC17(){System.runAs(new User(Id=UserInfo.getUserId())){one(17);}}
 @IsTest static void adaG17(){System.runAs(new User(Id=UserInfo.getUserId())){group1(17);}}
 @IsTest static void adaC18(){System.runAs(new User(Id=UserInfo.getUserId())){one(18);}}
 @IsTest static void adaG18(){System.runAs(new User(Id=UserInfo.getUserId())){group1(18);}}
 @IsTest static void adaC19(){System.runAs(new User(Id=UserInfo.getUserId())){one(19);}}
 @IsTest static void adaG19(){System.runAs(new User(Id=UserInfo.getUserId())){group1(19);}}
 @IsTest static void adaC20(){System.runAs(new User(Id=UserInfo.getUserId())){one(20);}}
 @IsTest static void adaG20(){System.runAs(new User(Id=UserInfo.getUserId())){group1(20);}}
 @IsTest static void adaC21(){System.runAs(new User(Id=UserInfo.getUserId())){one(21);}}
 @IsTest static void adaG21(){System.runAs(new User(Id=UserInfo.getUserId())){group1(21);}}
 @IsTest static void adaC22(){System.runAs(new User(Id=UserInfo.getUserId())){one(22);}}
 @IsTest static void adaG22(){System.runAs(new User(Id=UserInfo.getUserId())){group1(22);}}
 @IsTest static void adaC23(){System.runAs(new User(Id=UserInfo.getUserId())){one(23);}}
 @IsTest static void adaG23(){System.runAs(new User(Id=UserInfo.getUserId())){group1(23);}}
 @IsTest static void adaC24(){System.runAs(new User(Id=UserInfo.getUserId())){one(24);}}
 @IsTest static void adaG24(){System.runAs(new User(Id=UserInfo.getUserId())){group1(24);}}
 @IsTest static void adaC25(){System.runAs(new User(Id=UserInfo.getUserId())){one(25);}}
 @IsTest static void adaG25(){System.runAs(new User(Id=UserInfo.getUserId())){group1(25);}}
 @IsTest static void adaC26(){System.runAs(new User(Id=UserInfo.getUserId())){one(26);}}
 @IsTest static void adaG26(){System.runAs(new User(Id=UserInfo.getUserId())){group1(26);}}
 @IsTest static void adaC27(){System.runAs(new User(Id=UserInfo.getUserId())){one(27);}}
 @IsTest static void adaG27(){System.runAs(new User(Id=UserInfo.getUserId())){group1(27);}}
 @IsTest static void adaC28(){System.runAs(new User(Id=UserInfo.getUserId())){one(28);}}
 @IsTest static void adaG28(){System.runAs(new User(Id=UserInfo.getUserId())){group1(28);}}
 @IsTest static void adaC29(){System.runAs(new User(Id=UserInfo.getUserId())){one(29);}}
 @IsTest static void adaG29(){System.runAs(new User(Id=UserInfo.getUserId())){group1(29);}}
 @IsTest static void adaC30(){System.runAs(new User(Id=UserInfo.getUserId())){one(30);}}
 @IsTest static void adaG30(){System.runAs(new User(Id=UserInfo.getUserId())){group1(30);}}
 @IsTest static void adaC31(){System.runAs(new User(Id=UserInfo.getUserId())){one(31);}}
 @IsTest static void adaG31(){System.runAs(new User(Id=UserInfo.getUserId())){group1(31);}}
 @IsTest static void adaC32(){System.runAs(new User(Id=UserInfo.getUserId())){one(32);}}
 @IsTest static void adaG32(){System.runAs(new User(Id=UserInfo.getUserId())){group1(32);}}
 @IsTest static void adaC33(){System.runAs(new User(Id=UserInfo.getUserId())){one(33);}}
 @IsTest static void adaG33(){System.runAs(new User(Id=UserInfo.getUserId())){group1(33);}}
 @IsTest static void adaC34(){System.runAs(new User(Id=UserInfo.getUserId())){one(34);}}
 @IsTest static void adaG34(){System.runAs(new User(Id=UserInfo.getUserId())){group1(34);}}
 @IsTest static void adaC35(){System.runAs(new User(Id=UserInfo.getUserId())){one(35);}}
 @IsTest static void adaG35(){System.runAs(new User(Id=UserInfo.getUserId())){group1(35);}}
 @IsTest static void adaC36(){System.runAs(new User(Id=UserInfo.getUserId())){one(36);}}
 @IsTest static void adaG36(){System.runAs(new User(Id=UserInfo.getUserId())){group1(36);}}
 @IsTest static void adaC37(){System.runAs(new User(Id=UserInfo.getUserId())){one(37);}}
 @IsTest static void adaG37(){System.runAs(new User(Id=UserInfo.getUserId())){group1(37);}}
 @IsTest static void adaC38(){System.runAs(new User(Id=UserInfo.getUserId())){one(38);}}
 @IsTest static void adaG38(){System.runAs(new User(Id=UserInfo.getUserId())){group1(38);}}
 @IsTest static void adaC39(){System.runAs(new User(Id=UserInfo.getUserId())){one(39);}}
 @IsTest static void adaG39(){System.runAs(new User(Id=UserInfo.getUserId())){group1(39);}}
 @IsTest static void adaC40(){System.runAs(new User(Id=UserInfo.getUserId())){one(40);}}
 @IsTest static void adaG40(){System.runAs(new User(Id=UserInfo.getUserId())){group1(40);}}
 @IsTest static void adaC41(){System.runAs(new User(Id=UserInfo.getUserId())){one(41);}}
 @IsTest static void adaG41(){System.runAs(new User(Id=UserInfo.getUserId())){group1(41);}}
 @IsTest static void adaC42(){System.runAs(new User(Id=UserInfo.getUserId())){one(42);}}
 @IsTest static void adaG42(){System.runAs(new User(Id=UserInfo.getUserId())){group1(42);}}
 @IsTest static void adaC43(){System.runAs(new User(Id=UserInfo.getUserId())){one(43);}}
 @IsTest static void adaG43(){System.runAs(new User(Id=UserInfo.getUserId())){group1(43);}}
 @IsTest static void adaC44(){System.runAs(new User(Id=UserInfo.getUserId())){one(44);}}
 @IsTest static void adaG44(){System.runAs(new User(Id=UserInfo.getUserId())){group1(44);}}
 @IsTest static void adaC45(){System.runAs(new User(Id=UserInfo.getUserId())){one(45);}}
 @IsTest static void adaG45(){System.runAs(new User(Id=UserInfo.getUserId())){group1(45);}}
 @IsTest static void adaC46(){System.runAs(new User(Id=UserInfo.getUserId())){one(46);}}
 @IsTest static void adaG46(){System.runAs(new User(Id=UserInfo.getUserId())){group1(46);}}
 @IsTest static void adaC47(){System.runAs(new User(Id=UserInfo.getUserId())){one(47);}}
 @IsTest static void adaG47(){System.runAs(new User(Id=UserInfo.getUserId())){group1(47);}}
 @IsTest static void adaC48(){System.runAs(new User(Id=UserInfo.getUserId())){one(48);}}
 @IsTest static void adaG48(){System.runAs(new User(Id=UserInfo.getUserId())){group1(48);}}
 @IsTest static void adaC49(){System.runAs(new User(Id=UserInfo.getUserId())){one(49);}}
 @IsTest static void adaG49(){System.runAs(new User(Id=UserInfo.getUserId())){group1(49);}}
 @IsTest static void adaC50(){System.runAs(new User(Id=UserInfo.getUserId())){one(50);}}
 @IsTest static void adaG50(){System.runAs(new User(Id=UserInfo.getUserId())){group1(50);}}
 @IsTest static void adaC51(){System.runAs(new User(Id=UserInfo.getUserId())){one(51);}}
 @IsTest static void adaG51(){System.runAs(new User(Id=UserInfo.getUserId())){group1(51);}}
 @IsTest static void adaC52(){System.runAs(new User(Id=UserInfo.getUserId())){one(52);}}
 @IsTest static void adaG52(){System.runAs(new User(Id=UserInfo.getUserId())){group1(52);}}
 @IsTest static void adaC53(){System.runAs(new User(Id=UserInfo.getUserId())){one(53);}}
 @IsTest static void adaG53(){System.runAs(new User(Id=UserInfo.getUserId())){group1(53);}}
 @IsTest static void adaC54(){System.runAs(new User(Id=UserInfo.getUserId())){one(54);}}
 @IsTest static void adaG54(){System.runAs(new User(Id=UserInfo.getUserId())){group1(54);}}
 @IsTest static void adaC55(){System.runAs(new User(Id=UserInfo.getUserId())){one(55);}}
 @IsTest static void adaG55(){System.runAs(new User(Id=UserInfo.getUserId())){group1(55);}}
 @IsTest static void adaC56(){System.runAs(new User(Id=UserInfo.getUserId())){one(56);}}
 @IsTest static void adaG56(){System.runAs(new User(Id=UserInfo.getUserId())){group1(56);}}
 @IsTest static void adaC57(){System.runAs(new User(Id=UserInfo.getUserId())){one(57);}}
 @IsTest static void adaG57(){System.runAs(new User(Id=UserInfo.getUserId())){group1(57);}}
 @IsTest static void adaC58(){System.runAs(new User(Id=UserInfo.getUserId())){one(58);}}
 @IsTest static void adaG58(){System.runAs(new User(Id=UserInfo.getUserId())){group1(58);}}
 @IsTest static void adaC59(){System.runAs(new User(Id=UserInfo.getUserId())){one(59);}}
 @IsTest static void adaG59(){System.runAs(new User(Id=UserInfo.getUserId())){group1(59);}}
 @IsTest static void adaC60(){System.runAs(new User(Id=UserInfo.getUserId())){one(60);}}
 @IsTest static void adaG60(){System.runAs(new User(Id=UserInfo.getUserId())){group1(60);}}
 @IsTest static void adaC61(){System.runAs(new User(Id=UserInfo.getUserId())){one(61);}}
 @IsTest static void adaG61(){System.runAs(new User(Id=UserInfo.getUserId())){group1(61);}}
 @IsTest static void adaC62(){System.runAs(new User(Id=UserInfo.getUserId())){one(62);}}
 @IsTest static void adaG62(){System.runAs(new User(Id=UserInfo.getUserId())){group1(62);}}
 @IsTest static void adaC63(){System.runAs(new User(Id=UserInfo.getUserId())){one(63);}}
 @IsTest static void adaG63(){System.runAs(new User(Id=UserInfo.getUserId())){group1(63);}}
 @IsTest static void adaC64(){System.runAs(new User(Id=UserInfo.getUserId())){one(64);}}
 @IsTest static void adaG64(){System.runAs(new User(Id=UserInfo.getUserId())){group1(64);}}
 @IsTest static void adaC65(){System.runAs(new User(Id=UserInfo.getUserId())){one(65);}}
 @IsTest static void adaG65(){System.runAs(new User(Id=UserInfo.getUserId())){group1(65);}}
 @IsTest static void adaC66(){System.runAs(new User(Id=UserInfo.getUserId())){one(66);}}
 @IsTest static void adaG66(){System.runAs(new User(Id=UserInfo.getUserId())){group1(66);}}
 @IsTest static void adaC67(){System.runAs(new User(Id=UserInfo.getUserId())){one(67);}}
 @IsTest static void adaG67(){System.runAs(new User(Id=UserInfo.getUserId())){group1(67);}}
 @IsTest static void adaC68(){System.runAs(new User(Id=UserInfo.getUserId())){one(68);}}
 @IsTest static void adaG68(){System.runAs(new User(Id=UserInfo.getUserId())){group1(68);}}
 @IsTest static void adaC69(){System.runAs(new User(Id=UserInfo.getUserId())){one(69);}}
 @IsTest static void adaG69(){System.runAs(new User(Id=UserInfo.getUserId())){group1(69);}}
 @IsTest static void adaC70(){System.runAs(new User(Id=UserInfo.getUserId())){one(70);}}
 @IsTest static void adaG70(){System.runAs(new User(Id=UserInfo.getUserId())){group1(70);}}
 @IsTest static void stdC15(){System.runAs(stdu()){one(15);}}
 @IsTest static void stdG15(){System.runAs(stdu()){group1(15);}}
 @IsTest static void stdC16(){System.runAs(stdu()){one(16);}}
 @IsTest static void stdG16(){System.runAs(stdu()){group1(16);}}
 @IsTest static void stdC17(){System.runAs(stdu()){one(17);}}
 @IsTest static void stdG17(){System.runAs(stdu()){group1(17);}}
 @IsTest static void stdC18(){System.runAs(stdu()){one(18);}}
 @IsTest static void stdG18(){System.runAs(stdu()){group1(18);}}
 @IsTest static void stdC19(){System.runAs(stdu()){one(19);}}
 @IsTest static void stdG19(){System.runAs(stdu()){group1(19);}}
 @IsTest static void stdC20(){System.runAs(stdu()){one(20);}}
 @IsTest static void stdG20(){System.runAs(stdu()){group1(20);}}
 @IsTest static void stdC21(){System.runAs(stdu()){one(21);}}
 @IsTest static void stdG21(){System.runAs(stdu()){group1(21);}}
 @IsTest static void stdC22(){System.runAs(stdu()){one(22);}}
 @IsTest static void stdG22(){System.runAs(stdu()){group1(22);}}
 @IsTest static void stdC23(){System.runAs(stdu()){one(23);}}
 @IsTest static void stdG23(){System.runAs(stdu()){group1(23);}}
 @IsTest static void stdC24(){System.runAs(stdu()){one(24);}}
 @IsTest static void stdG24(){System.runAs(stdu()){group1(24);}}
 @IsTest static void stdC25(){System.runAs(stdu()){one(25);}}
 @IsTest static void stdG25(){System.runAs(stdu()){group1(25);}}
 @IsTest static void stdC26(){System.runAs(stdu()){one(26);}}
 @IsTest static void stdG26(){System.runAs(stdu()){group1(26);}}
 @IsTest static void stdC27(){System.runAs(stdu()){one(27);}}
 @IsTest static void stdG27(){System.runAs(stdu()){group1(27);}}
 @IsTest static void stdC28(){System.runAs(stdu()){one(28);}}
 @IsTest static void stdG28(){System.runAs(stdu()){group1(28);}}
 @IsTest static void stdC29(){System.runAs(stdu()){one(29);}}
 @IsTest static void stdG29(){System.runAs(stdu()){group1(29);}}
 @IsTest static void stdC30(){System.runAs(stdu()){one(30);}}
 @IsTest static void stdG30(){System.runAs(stdu()){group1(30);}}
 @IsTest static void stdC31(){System.runAs(stdu()){one(31);}}
 @IsTest static void stdG31(){System.runAs(stdu()){group1(31);}}
 @IsTest static void stdC32(){System.runAs(stdu()){one(32);}}
 @IsTest static void stdG32(){System.runAs(stdu()){group1(32);}}
 @IsTest static void stdC33(){System.runAs(stdu()){one(33);}}
 @IsTest static void stdG33(){System.runAs(stdu()){group1(33);}}
 @IsTest static void stdC34(){System.runAs(stdu()){one(34);}}
 @IsTest static void stdG34(){System.runAs(stdu()){group1(34);}}
 @IsTest static void stdC35(){System.runAs(stdu()){one(35);}}
 @IsTest static void stdG35(){System.runAs(stdu()){group1(35);}}
 @IsTest static void stdC36(){System.runAs(stdu()){one(36);}}
 @IsTest static void stdG36(){System.runAs(stdu()){group1(36);}}
 @IsTest static void stdC37(){System.runAs(stdu()){one(37);}}
 @IsTest static void stdG37(){System.runAs(stdu()){group1(37);}}
 @IsTest static void stdC38(){System.runAs(stdu()){one(38);}}
 @IsTest static void stdG38(){System.runAs(stdu()){group1(38);}}
 @IsTest static void stdC39(){System.runAs(stdu()){one(39);}}
 @IsTest static void stdG39(){System.runAs(stdu()){group1(39);}}
 @IsTest static void stdC40(){System.runAs(stdu()){one(40);}}
 @IsTest static void stdG40(){System.runAs(stdu()){group1(40);}}
 @IsTest static void stdC41(){System.runAs(stdu()){one(41);}}
 @IsTest static void stdG41(){System.runAs(stdu()){group1(41);}}
 @IsTest static void stdC42(){System.runAs(stdu()){one(42);}}
 @IsTest static void stdG42(){System.runAs(stdu()){group1(42);}}
 @IsTest static void stdC43(){System.runAs(stdu()){one(43);}}
 @IsTest static void stdG43(){System.runAs(stdu()){group1(43);}}
 @IsTest static void stdC44(){System.runAs(stdu()){one(44);}}
 @IsTest static void stdG44(){System.runAs(stdu()){group1(44);}}
 @IsTest static void stdC45(){System.runAs(stdu()){one(45);}}
 @IsTest static void stdG45(){System.runAs(stdu()){group1(45);}}
 @IsTest static void stdC46(){System.runAs(stdu()){one(46);}}
 @IsTest static void stdG46(){System.runAs(stdu()){group1(46);}}
 @IsTest static void stdC47(){System.runAs(stdu()){one(47);}}
 @IsTest static void stdG47(){System.runAs(stdu()){group1(47);}}
 @IsTest static void stdC48(){System.runAs(stdu()){one(48);}}
 @IsTest static void stdG48(){System.runAs(stdu()){group1(48);}}
 @IsTest static void stdC49(){System.runAs(stdu()){one(49);}}
 @IsTest static void stdG49(){System.runAs(stdu()){group1(49);}}
 @IsTest static void stdC50(){System.runAs(stdu()){one(50);}}
 @IsTest static void stdG50(){System.runAs(stdu()){group1(50);}}
 @IsTest static void stdC51(){System.runAs(stdu()){one(51);}}
 @IsTest static void stdG51(){System.runAs(stdu()){group1(51);}}
 @IsTest static void stdC52(){System.runAs(stdu()){one(52);}}
 @IsTest static void stdG52(){System.runAs(stdu()){group1(52);}}
 @IsTest static void stdC53(){System.runAs(stdu()){one(53);}}
 @IsTest static void stdG53(){System.runAs(stdu()){group1(53);}}
 @IsTest static void stdC54(){System.runAs(stdu()){one(54);}}
 @IsTest static void stdG54(){System.runAs(stdu()){group1(54);}}
 @IsTest static void stdC55(){System.runAs(stdu()){one(55);}}
 @IsTest static void stdG55(){System.runAs(stdu()){group1(55);}}
 @IsTest static void stdC56(){System.runAs(stdu()){one(56);}}
 @IsTest static void stdG56(){System.runAs(stdu()){group1(56);}}
 @IsTest static void stdC57(){System.runAs(stdu()){one(57);}}
 @IsTest static void stdG57(){System.runAs(stdu()){group1(57);}}
 @IsTest static void stdC58(){System.runAs(stdu()){one(58);}}
 @IsTest static void stdG58(){System.runAs(stdu()){group1(58);}}
 @IsTest static void stdC59(){System.runAs(stdu()){one(59);}}
 @IsTest static void stdG59(){System.runAs(stdu()){group1(59);}}
 @IsTest static void stdC60(){System.runAs(stdu()){one(60);}}
 @IsTest static void stdG60(){System.runAs(stdu()){group1(60);}}
 @IsTest static void stdC61(){System.runAs(stdu()){one(61);}}
 @IsTest static void stdG61(){System.runAs(stdu()){group1(61);}}
 @IsTest static void stdC62(){System.runAs(stdu()){one(62);}}
 @IsTest static void stdG62(){System.runAs(stdu()){group1(62);}}
 @IsTest static void stdC63(){System.runAs(stdu()){one(63);}}
 @IsTest static void stdG63(){System.runAs(stdu()){group1(63);}}
 @IsTest static void stdC64(){System.runAs(stdu()){one(64);}}
 @IsTest static void stdG64(){System.runAs(stdu()){group1(64);}}
 @IsTest static void stdC65(){System.runAs(stdu()){one(65);}}
 @IsTest static void stdG65(){System.runAs(stdu()){group1(65);}}
 @IsTest static void stdC66(){System.runAs(stdu()){one(66);}}
 @IsTest static void stdG66(){System.runAs(stdu()){group1(66);}}
 @IsTest static void stdC67(){System.runAs(stdu()){one(67);}}
 @IsTest static void stdG67(){System.runAs(stdu()){group1(67);}}
 @IsTest static void stdC68(){System.runAs(stdu()){one(68);}}
 @IsTest static void stdG68(){System.runAs(stdu()){group1(68);}}
 @IsTest static void stdC69(){System.runAs(stdu()){one(69);}}
 @IsTest static void stdG69(){System.runAs(stdu()){group1(69);}}
 @IsTest static void stdC70(){System.runAs(stdu()){one(70);}}
 @IsTest static void stdG70(){System.runAs(stdu()){group1(70);}}
 @IsTest static void rasC15(){System.runAs(reader()){one(15);}}
 @IsTest static void rasG15(){System.runAs(reader()){group1(15);}}
 @IsTest static void rasC16(){System.runAs(reader()){one(16);}}
 @IsTest static void rasG16(){System.runAs(reader()){group1(16);}}
 @IsTest static void rasC17(){System.runAs(reader()){one(17);}}
 @IsTest static void rasG17(){System.runAs(reader()){group1(17);}}
 @IsTest static void rasC18(){System.runAs(reader()){one(18);}}
 @IsTest static void rasG18(){System.runAs(reader()){group1(18);}}
 @IsTest static void rasC19(){System.runAs(reader()){one(19);}}
 @IsTest static void rasG19(){System.runAs(reader()){group1(19);}}
 @IsTest static void rasC20(){System.runAs(reader()){one(20);}}
 @IsTest static void rasG20(){System.runAs(reader()){group1(20);}}
 @IsTest static void rasC21(){System.runAs(reader()){one(21);}}
 @IsTest static void rasG21(){System.runAs(reader()){group1(21);}}
 @IsTest static void rasC22(){System.runAs(reader()){one(22);}}
 @IsTest static void rasG22(){System.runAs(reader()){group1(22);}}
 @IsTest static void rasC23(){System.runAs(reader()){one(23);}}
 @IsTest static void rasG23(){System.runAs(reader()){group1(23);}}
 @IsTest static void rasC24(){System.runAs(reader()){one(24);}}
 @IsTest static void rasG24(){System.runAs(reader()){group1(24);}}
 @IsTest static void rasC25(){System.runAs(reader()){one(25);}}
 @IsTest static void rasG25(){System.runAs(reader()){group1(25);}}
 @IsTest static void rasC26(){System.runAs(reader()){one(26);}}
 @IsTest static void rasG26(){System.runAs(reader()){group1(26);}}
 @IsTest static void rasC27(){System.runAs(reader()){one(27);}}
 @IsTest static void rasG27(){System.runAs(reader()){group1(27);}}
 @IsTest static void rasC28(){System.runAs(reader()){one(28);}}
 @IsTest static void rasG28(){System.runAs(reader()){group1(28);}}
 @IsTest static void rasC29(){System.runAs(reader()){one(29);}}
 @IsTest static void rasG29(){System.runAs(reader()){group1(29);}}
 @IsTest static void rasC30(){System.runAs(reader()){one(30);}}
 @IsTest static void rasG30(){System.runAs(reader()){group1(30);}}
 @IsTest static void rasC31(){System.runAs(reader()){one(31);}}
 @IsTest static void rasG31(){System.runAs(reader()){group1(31);}}
 @IsTest static void rasC32(){System.runAs(reader()){one(32);}}
 @IsTest static void rasG32(){System.runAs(reader()){group1(32);}}
 @IsTest static void rasC33(){System.runAs(reader()){one(33);}}
 @IsTest static void rasG33(){System.runAs(reader()){group1(33);}}
 @IsTest static void rasC34(){System.runAs(reader()){one(34);}}
 @IsTest static void rasG34(){System.runAs(reader()){group1(34);}}
 @IsTest static void rasC35(){System.runAs(reader()){one(35);}}
 @IsTest static void rasG35(){System.runAs(reader()){group1(35);}}
 @IsTest static void rasC36(){System.runAs(reader()){one(36);}}
 @IsTest static void rasG36(){System.runAs(reader()){group1(36);}}
 @IsTest static void rasC37(){System.runAs(reader()){one(37);}}
 @IsTest static void rasG37(){System.runAs(reader()){group1(37);}}
 @IsTest static void rasC38(){System.runAs(reader()){one(38);}}
 @IsTest static void rasG38(){System.runAs(reader()){group1(38);}}
 @IsTest static void rasC39(){System.runAs(reader()){one(39);}}
 @IsTest static void rasG39(){System.runAs(reader()){group1(39);}}
 @IsTest static void rasC40(){System.runAs(reader()){one(40);}}
 @IsTest static void rasG40(){System.runAs(reader()){group1(40);}}
 @IsTest static void rasC41(){System.runAs(reader()){one(41);}}
 @IsTest static void rasG41(){System.runAs(reader()){group1(41);}}
 @IsTest static void rasC42(){System.runAs(reader()){one(42);}}
 @IsTest static void rasG42(){System.runAs(reader()){group1(42);}}
 @IsTest static void rasC43(){System.runAs(reader()){one(43);}}
 @IsTest static void rasG43(){System.runAs(reader()){group1(43);}}
 @IsTest static void rasC44(){System.runAs(reader()){one(44);}}
 @IsTest static void rasG44(){System.runAs(reader()){group1(44);}}
 @IsTest static void rasC45(){System.runAs(reader()){one(45);}}
 @IsTest static void rasG45(){System.runAs(reader()){group1(45);}}
 @IsTest static void rasC46(){System.runAs(reader()){one(46);}}
 @IsTest static void rasG46(){System.runAs(reader()){group1(46);}}
 @IsTest static void rasC47(){System.runAs(reader()){one(47);}}
 @IsTest static void rasG47(){System.runAs(reader()){group1(47);}}
 @IsTest static void rasC48(){System.runAs(reader()){one(48);}}
 @IsTest static void rasG48(){System.runAs(reader()){group1(48);}}
 @IsTest static void rasC49(){System.runAs(reader()){one(49);}}
 @IsTest static void rasG49(){System.runAs(reader()){group1(49);}}
 @IsTest static void rasC50(){System.runAs(reader()){one(50);}}
 @IsTest static void rasG50(){System.runAs(reader()){group1(50);}}
 @IsTest static void rasC51(){System.runAs(reader()){one(51);}}
 @IsTest static void rasG51(){System.runAs(reader()){group1(51);}}
 @IsTest static void rasC52(){System.runAs(reader()){one(52);}}
 @IsTest static void rasG52(){System.runAs(reader()){group1(52);}}
 @IsTest static void rasC53(){System.runAs(reader()){one(53);}}
 @IsTest static void rasG53(){System.runAs(reader()){group1(53);}}
 @IsTest static void rasC54(){System.runAs(reader()){one(54);}}
 @IsTest static void rasG54(){System.runAs(reader()){group1(54);}}
 @IsTest static void rasC55(){System.runAs(reader()){one(55);}}
 @IsTest static void rasG55(){System.runAs(reader()){group1(55);}}
 @IsTest static void rasC56(){System.runAs(reader()){one(56);}}
 @IsTest static void rasG56(){System.runAs(reader()){group1(56);}}
 @IsTest static void rasC57(){System.runAs(reader()){one(57);}}
 @IsTest static void rasG57(){System.runAs(reader()){group1(57);}}
 @IsTest static void rasC58(){System.runAs(reader()){one(58);}}
 @IsTest static void rasG58(){System.runAs(reader()){group1(58);}}
 @IsTest static void rasC59(){System.runAs(reader()){one(59);}}
 @IsTest static void rasG59(){System.runAs(reader()){group1(59);}}
 @IsTest static void rasC60(){System.runAs(reader()){one(60);}}
 @IsTest static void rasG60(){System.runAs(reader()){group1(60);}}
 @IsTest static void rasC61(){System.runAs(reader()){one(61);}}
 @IsTest static void rasG61(){System.runAs(reader()){group1(61);}}
 @IsTest static void rasC62(){System.runAs(reader()){one(62);}}
 @IsTest static void rasG62(){System.runAs(reader()){group1(62);}}
 @IsTest static void rasC63(){System.runAs(reader()){one(63);}}
 @IsTest static void rasG63(){System.runAs(reader()){group1(63);}}
 @IsTest static void rasC64(){System.runAs(reader()){one(64);}}
 @IsTest static void rasG64(){System.runAs(reader()){group1(64);}}
 @IsTest static void rasC65(){System.runAs(reader()){one(65);}}
 @IsTest static void rasG65(){System.runAs(reader()){group1(65);}}
 @IsTest static void rasC66(){System.runAs(reader()){one(66);}}
 @IsTest static void rasG66(){System.runAs(reader()){group1(66);}}
 @IsTest static void rasC67(){System.runAs(reader()){one(67);}}
 @IsTest static void rasG67(){System.runAs(reader()){group1(67);}}
 @IsTest static void rasC68(){System.runAs(reader()){one(68);}}
 @IsTest static void rasG68(){System.runAs(reader()){group1(68);}}
 @IsTest static void rasC69(){System.runAs(reader()){one(69);}}
 @IsTest static void rasG69(){System.runAs(reader()){group1(69);}}
 @IsTest static void rasC70(){System.runAs(reader()){one(70);}}
 @IsTest static void rasG70(){System.runAs(reader()){group1(70);}}
}
