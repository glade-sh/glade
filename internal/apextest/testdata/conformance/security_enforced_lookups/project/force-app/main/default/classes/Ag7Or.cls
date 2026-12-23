@IsTest(SeeAllData=false)
private without sharing class Ag7Or {


 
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
 // Ordinary queries of public Apex projects, renamed to this project's objects.
 private static final List<String> QUERIES=new List<String>{
  'SELECT Id, Name, RecordType.DeveloperName FROM Account WHERE RecordType.DeveloperName=\'V35IaRt\' WITH SECURITY_ENFORCED  LIMIT 5',
  'SELECT Id, Name, RecordType.Name FROM Contact WHERE RecordType.DeveloperName=\'V35IaRt\' WITH SECURITY_ENFORCED',
  'SELECT Id FROM Lead WHERE RecordType.DeveloperName=\'V35IaRt\' AND IsConverted=false WITH SECURITY_ENFORCED',
  'SELECT Id, Subject FROM Task WHERE RecordType.DeveloperName=\'V35IaRt\' AND IsClosed=false WITH SECURITY_ENFORCED',
  'SELECT Id, Name FROM Product2 WHERE RecordType.DeveloperName=\'V35IaRt\' AND IsActive=true WITH SECURITY_ENFORCED',
  'SELECT Id, Name FROM V35IaR__c WHERE RecordType.DeveloperName=\'V35IaRt\' WITH SECURITY_ENFORCED',
  'SELECT Id, Name, RecordType.DeveloperName FROM V35IaR__c WITH SECURITY_ENFORCED ORDER BY Name',
  'SELECT Id, Owner.Name FROM Account WITH SECURITY_ENFORCED LIMIT 10',
  'SELECT Id, Owner.Name, Owner.Email FROM Account WHERE Owner.IsActive=true WITH SECURITY_ENFORCED',
  'SELECT Id, CreatedBy.Name, CreatedDate FROM Account WITH SECURITY_ENFORCED ORDER BY CreatedDate DESC LIMIT 5',
  'SELECT Id, LastModifiedBy.Name, LastModifiedDate FROM Contact WITH SECURITY_ENFORCED ORDER BY LastModifiedDate',
  'SELECT Id, Name, Account.Name FROM Contact WHERE AccountId != null WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Account.Owner.Email FROM Contact WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Account.Owner.Name, Account.Owner.Manager.Name FROM Opportunity WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Account.Name, Account.Parent.Name FROM Opportunity WHERE Account.Parent.Name LIKE \'v35%\' WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Account.Parent.Parent.Name FROM Opportunity WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Parent.Name, Parent.Parent.Name FROM Account WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Profile.Name FROM User WHERE Profile.Name=\'Standard User\' WITH SECURITY_ENFORCED',
  'SELECT Id, Name FROM User WHERE Profile.Name=\'System Administrator\' AND IsActive=true WITH SECURITY_ENFORCED LIMIT 1',
  'SELECT Id, Name, Profile.Name, UserRole.Name FROM User WITH SECURITY_ENFORCED LIMIT 5',
  'SELECT Id, Name, Manager.Name, Manager.Email FROM User WITH SECURITY_ENFORCED LIMIT 5',
  'SELECT Id, Profile.UserLicense.Name FROM User WHERE Profile.UserLicense.LicenseDefinitionKey=\'SFDC\' WITH SECURITY_ENFORCED',
  'SELECT Id, (SELECT Id, Name FROM Contacts) FROM Account WITH SECURITY_ENFORCED',
  'SELECT Id, Name, (SELECT Id, Name, Owner.Name FROM Contacts) FROM Account WITH SECURITY_ENFORCED',
  'SELECT Id, (SELECT Id, Name, StageName FROM Opportunities WHERE IsClosed=false) FROM Account WITH SECURITY_ENFORCED',
  'SELECT Id, Name, (SELECT Id, CreatedBy.Name FROM Opportunities ORDER BY CreatedDate) FROM Account WITH SECURITY_ENFORCED',
  'SELECT Id, (SELECT Id, Subject, Owner.Name FROM Tasks) FROM Account WITH SECURITY_ENFORCED',
  'SELECT Id, Name FROM Account WHERE Id IN (SELECT AccountId FROM Contact) WITH SECURITY_ENFORCED',
  'SELECT Id, Name FROM Account WHERE Id NOT IN (SELECT AccountId FROM Opportunity WHERE IsWon=true) WITH SECURITY_ENFORCED',
  'SELECT Id, Name FROM Account WHERE OwnerId IN (SELECT Id FROM User WHERE Profile.Name=\'Standard User\') WITH SECURITY_ENFORCED',
  'SELECT Id, Subject, What.Name, Who.Name FROM Task WITH SECURITY_ENFORCED',
  'SELECT Id, Subject, Owner.Name FROM Task WHERE Status != \'Completed\' WITH SECURITY_ENFORCED',
  'SELECT Id, Subject, Account.Name FROM Task WHERE Account.Name=\'v35ia child\' WITH SECURITY_ENFORCED',
  'SELECT Id, Subject, Owner.Name FROM Event WITH SECURITY_ENFORCED',
  'SELECT Id, CaseNumber, Owner.Name FROM Case WHERE Owner.Type=\'Queue\' WITH SECURITY_ENFORCED',
  'SELECT Id, CaseNumber, Contact.Name, Contact.Email, Account.Name FROM Case WITH SECURITY_ENFORCED',
  'SELECT Id, CaseNumber, Contact.Account.Owner.Name FROM Case WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Owner.Name, Owner.Alias FROM Lead WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Owner.Name FROM Opportunity WHERE Owner.Profile.Name=\'Standard User\' WITH SECURITY_ENFORCED',
  'SELECT Owner.Name, COUNT(Id) total FROM Opportunity WITH SECURITY_ENFORCED GROUP BY Owner.Name',
  'SELECT Account.Name, SUM(Amount) total FROM Opportunity WITH SECURITY_ENFORCED GROUP BY Account.Name ORDER BY SUM(Amount) DESC',
  'SELECT RecordType.DeveloperName, COUNT(Id) total FROM Account WITH SECURITY_ENFORCED GROUP BY RecordType.DeveloperName',
  'SELECT Account.RecordType.Name, COUNT(Id) total FROM Contact WITH SECURITY_ENFORCED GROUP BY Account.RecordType.Name',
  'SELECT StageName, MAX(Amount) biggest FROM Opportunity WHERE Account.Name != null WITH SECURITY_ENFORCED GROUP BY StageName',
  'SELECT COUNT(Id) total, Owner.Id FROM Case WITH SECURITY_ENFORCED GROUP BY Owner.Id',
  'SELECT COUNT() FROM Contact WHERE Account.Name LIKE \'v35%\' WITH SECURITY_ENFORCED',
  'SELECT COUNT() FROM Task WHERE Owner.Name=\'V35IaReader\' WITH SECURITY_ENFORCED',
  'SELECT Id, PermissionSet.Name, Assignee.Name FROM PermissionSetAssignment WHERE PermissionSet.IsOwnedByProfile=false WITH SECURITY_ENFORCED',
  'SELECT Id, Assignee.Profile.Name FROM PermissionSetAssignment WHERE PermissionSet.Name=\'V35IaReader\' WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Profile.Name FROM PermissionSet WHERE IsOwnedByProfile=true WITH SECURITY_ENFORCED LIMIT 5',
  'SELECT Id, Group.DeveloperName FROM GroupMember WHERE Group.Type=\'Queue\' WITH SECURITY_ENFORCED',
  'SELECT Id, Queue.DeveloperName, SobjectType FROM QueueSobject WITH SECURITY_ENFORCED',
  'SELECT Id, Product2.Name, Pricebook2.IsStandard FROM PricebookEntry WHERE Product2.IsActive=true WITH SECURITY_ENFORCED',
  'SELECT Id, Quantity, PricebookEntry.Product2.Name, Opportunity.Account.Name FROM OpportunityLineItem WITH SECURITY_ENFORCED',
  'SELECT Id, Contact.Email, Campaign.Name, Lead.Company FROM CampaignMember WITH SECURITY_ENFORCED',
  'SELECT Id, Status, ApexClass.Name, CreatedBy.Name FROM AsyncApexJob WHERE ApexClass.NamespacePrefix=null WITH SECURITY_ENFORCED',
  'SELECT Id, CronJobDetail.Name, CronJobDetail.JobType FROM CronTrigger WITH SECURITY_ENFORCED',
  'SELECT Id, ContentDocument.Title, ContentDocument.LatestPublishedVersion.Title FROM ContentVersion WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Parent__r.Name, Parent__r.POk__c FROM V35Ia__c WHERE Parent__r.Name=\'p1\' WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Ia__r.Parent__r.Name, Ia__r.Owner.Name FROM V35IaC__c WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Ia__r.Name, Ia__r.CreatedBy.Name FROM V35IaC__c WHERE Ia__r.Parent__r.Name != null WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Master__r.Name, Master__r.Owner.Name FROM V35IaM__c WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Owner.Name, Owner.Username, CreatedBy.Username FROM V35Ia__c WITH SECURITY_ENFORCED',
  'SELECT Id, Name, Owner.Name FROM V35Ia__c WHERE Owner.Profile.Name=\'System Administrator\' WITH SECURITY_ENFORCED',
  'SELECT Id, Name, RecordType.DeveloperName, Owner.UserRole.Name FROM Account WITH SECURITY_ENFORCED',
  'SELECT Id, FirstName, LastName, Account.Industry, ReportsTo.Name FROM Contact WITH SECURITY_ENFORCED'
 };
 private static void go(Integer start){
  List<String> o=new List<String>();
  // Query 44 has its own method.
  for(Integer i=start;i<(start==44?45:start+6)&&i<QUERIES.size();i++){
   if(i==44&&start!=44)continue;
   String k='q'+String.valueOf(i).leftPad(2,'0');
   try{if(QUERIES[i].startsWith('SELECT COUNT() '))Database.countQuery(QUERIES[i]);else Database.query(QUERIES[i]);o.add(k+'=ok');}catch(Exception e){o.add(k+'='+obs(e));}
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void norQ00(){go(0);}
 @IsTest static void norQ06(){go(6);}
 @IsTest static void norQ12(){go(12);}
 @IsTest static void norQ18(){go(18);}
 @IsTest static void norQ24(){go(24);}
 @IsTest static void norQ30(){go(30);}
 @IsTest static void norQ36(){go(36);}
 @IsTest static void norQ42(){go(42);}
 @IsTest static void norQ44(){go(44);}
 @IsTest static void norQ48(){go(48);}
 @IsTest static void norQ54(){go(54);}
 @IsTest static void norQ60(){go(60);}
 @IsTest static void adaQ00(){System.runAs(new User(Id=UserInfo.getUserId())){go(0);}}
 @IsTest static void adaQ06(){System.runAs(new User(Id=UserInfo.getUserId())){go(6);}}
 @IsTest static void adaQ12(){System.runAs(new User(Id=UserInfo.getUserId())){go(12);}}
 @IsTest static void adaQ18(){System.runAs(new User(Id=UserInfo.getUserId())){go(18);}}
 @IsTest static void adaQ24(){System.runAs(new User(Id=UserInfo.getUserId())){go(24);}}
 @IsTest static void adaQ30(){System.runAs(new User(Id=UserInfo.getUserId())){go(30);}}
 @IsTest static void adaQ36(){System.runAs(new User(Id=UserInfo.getUserId())){go(36);}}
 @IsTest static void adaQ42(){System.runAs(new User(Id=UserInfo.getUserId())){go(42);}}
 @IsTest static void adaQ44(){System.runAs(new User(Id=UserInfo.getUserId())){go(44);}}
 @IsTest static void adaQ48(){System.runAs(new User(Id=UserInfo.getUserId())){go(48);}}
 @IsTest static void adaQ54(){System.runAs(new User(Id=UserInfo.getUserId())){go(54);}}
 @IsTest static void adaQ60(){System.runAs(new User(Id=UserInfo.getUserId())){go(60);}}
 @IsTest static void stdQ00(){System.runAs(stdu()){go(0);}}
 @IsTest static void stdQ06(){System.runAs(stdu()){go(6);}}
 @IsTest static void stdQ12(){System.runAs(stdu()){go(12);}}
 @IsTest static void stdQ18(){System.runAs(stdu()){go(18);}}
 @IsTest static void stdQ24(){System.runAs(stdu()){go(24);}}
 @IsTest static void stdQ30(){System.runAs(stdu()){go(30);}}
 @IsTest static void stdQ36(){System.runAs(stdu()){go(36);}}
 @IsTest static void stdQ42(){System.runAs(stdu()){go(42);}}
 @IsTest static void stdQ44(){System.runAs(stdu()){go(44);}}
 @IsTest static void stdQ48(){System.runAs(stdu()){go(48);}}
 @IsTest static void stdQ54(){System.runAs(stdu()){go(54);}}
 @IsTest static void stdQ60(){System.runAs(stdu()){go(60);}}
 @IsTest static void rasQ00(){System.runAs(reader()){go(0);}}
 @IsTest static void rasQ06(){System.runAs(reader()){go(6);}}
 @IsTest static void rasQ12(){System.runAs(reader()){go(12);}}
 @IsTest static void rasQ18(){System.runAs(reader()){go(18);}}
 @IsTest static void rasQ24(){System.runAs(reader()){go(24);}}
 @IsTest static void rasQ30(){System.runAs(reader()){go(30);}}
 @IsTest static void rasQ36(){System.runAs(reader()){go(36);}}
 @IsTest static void rasQ42(){System.runAs(reader()){go(42);}}
 @IsTest static void rasQ44(){System.runAs(reader()){go(44);}}
 @IsTest static void rasQ48(){System.runAs(reader()){go(48);}}
 @IsTest static void rasQ54(){System.runAs(reader()){go(54);}}
 @IsTest static void rasQ60(){System.runAs(reader()){go(60);}}
}
