@IsTest(SeeAllData=false)
private without sharing class Ag7Rt {

 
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
  'Account:RecordType.Name','Account:RecordType.DeveloperName','Account:RecordType.Id','Account:Owner.Name',
  'Account:Owner.Email','Account:Owner.Profile.Name','Account:Owner.UserRole.Name','Account:Parent.Name',
  'Account:Parent.Id','Account:Parent.Industry','Account:Parent.Owner.Name','Account:Parent.RecordType.Name',
  'Account:CreatedBy.Name','Account:CreatedBy.Profile.Name','Account:CreatedBy.Email','Account:LastModifiedBy.Name',
  'Contact:Account.Name','Contact:Account.Industry','Contact:Account.RecordType.Name','Contact:Account.Owner.Name',
  'Contact:RecordType.Name','Contact:RecordType.DeveloperName','Contact:Owner.Name','Contact:Owner.Email',
  'Contact:ReportsTo.Name','Contact:CreatedBy.Name','Case:Account.Name','Case:Contact.Name',
  'Case:Contact.Email','Case:Contact.Account.Name','Case:Parent.CaseNumber','Case:Owner.Name',
  'Case:Owner.Email','Case:Owner.Type','Case:Owner.Id','Case:CreatedBy.Name',
  'Lead:Owner.Name','Lead:Owner.Type','Lead:ConvertedAccount.Name','Opportunity:Account.Name',
  'Opportunity:Account.Industry','Opportunity:Account.Owner.Name','Opportunity:Account.RecordType.Name','Opportunity:Account.Parent.Name',
  'Opportunity:Owner.Name','Opportunity:Owner.Email','Opportunity:Owner.Profile.Name','Opportunity:Campaign.Name',
  'Opportunity:Pricebook2.Name','Task:What.Name','Task:Who.Name','Task:Who.Type',
  'Task:Owner.Name','Task:Account.Name','Event:What.Name','Event:Owner.Name',
  'User:Profile.Name','User:UserRole.Name','User:Manager.Name','User:Profile.UserLicense.Name',
  'User:Contact.Name','PermissionSet:Profile.Name','PermissionSet:License.Name','PermissionSetAssignment:PermissionSet.Name',
  'PermissionSetAssignment:PermissionSet.Label','PermissionSetAssignment:Assignee.Name','PermissionSetAssignment:PermissionSet.Profile.Name','PermissionSetAssignment:PermissionSet.IsOwnedByProfile',
  'CampaignMember:Contact.Name','CampaignMember:Campaign.Name','CampaignMember:Lead.Name','OpportunityLineItem:Product2.Name',
  'OpportunityLineItem:PricebookEntry.Product2.Name','OpportunityLineItem:Opportunity.Name','OpportunityLineItem:Opportunity.Account.Name','OpportunityLineItem:PricebookEntry.Pricebook2.Name',
  'OpportunityContactRole:Contact.Name','OpportunityContactRole:Opportunity.Name','PricebookEntry:Product2.Name','PricebookEntry:Pricebook2.Name',
  'GroupMember:Group.Name','GroupMember:Group.DeveloperName','QueueSobject:Queue.Name','QueueSobject:Queue.DeveloperName',
  'Attachment:Parent.Name','Attachment:Owner.Name','ObjectPermissions:Parent.Name','ObjectPermissions:Parent.Profile.Name',
  'FieldPermissions:Parent.Name','SetupEntityAccess:Parent.Name','ContentVersion:ContentDocument.Title','ContentVersion:Owner.Name',
  'CaseComment:Parent.CaseNumber','AsyncApexJob:ApexClass.Name','AsyncApexJob:CreatedBy.Name','CronTrigger:CronJobDetail.Name',
  'AccountShare:Account.Name','Contract:Account.Name','Contract:Owner.Name','Asset:Account.Name',
  'Asset:Product2.Name','EmailMessage:Parent.CaseNumber','Product2:CreatedBy.Name','RecordType:CreatedBy.Name',
  'V35Ia__c:Parent__r.Name','V35Ia__c:Parent__r.POk__c','V35Ia__c:Parent__r.PD1__c','V35Ia__c:Parent__r.OwnerId',
  'V35Ia__c:Parent__r.CreatedBy.Name','V35Ia__c:Parent__r.Owner.Name','V35Ia__c:DParent__r.POk__c','V35Ia__c:DParent__r.Name',
  'V35Ia__c:DParent__r.Id','V35Ia__c:XRef__r.Name','V35Ia__c:XRef__r.Id','V35Ia__c:Owner.Name',
  'V35Ia__c:Owner.Email','V35Ia__c:Owner.Type','V35Ia__c:CreatedBy.Name','V35Ia__c:CreatedBy.Profile.Name',
  'V35Ia__c:CreatedBy.Email','V35Ia__c:LastModifiedBy.Name'
 };
 private static void ask(List<String> o,String k,String q){try{List<SObject> r=Database.query(q);o.add(k+'=ok');}catch(Exception e){o.add(k+'='+obs(e));}}
 private static void go(Integer start){
  List<String> o=new List<String>();
  for(Integer i=start;i<start+5&&i<PATHS.size();i++){
   List<String> x=PATHS[i].split(':');String b=x[0]+'.'+x[1]+' ',f=x[1],s=x[0];
   ask(o,b+'sel','SELECT Id, '+f+' FROM '+s+' WITH SECURITY_ENFORCED LIMIT 1');
   if(s!='Attachment')ask(o,b+'whr','SELECT Id FROM '+s+' WHERE '+f+' != null WITH SECURITY_ENFORCED LIMIT 1');
   ask(o,b+'ord','SELECT Id FROM '+s+' WITH SECURITY_ENFORCED ORDER BY '+f+' LIMIT 1');
   if(!f.endsWith('CaseNumber')&&!f.endsWith('Title'))ask(o,b+'grp','SELECT COUNT(Id) t FROM '+s+' WITH SECURITY_ENFORCED GROUP BY '+f+' LIMIT 1');
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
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
 @IsTest static void std010(){System.runAs(stdu()){go(50);}}
 @IsTest static void std011(){System.runAs(stdu()){go(55);}}
 @IsTest static void std012(){System.runAs(stdu()){go(60);}}
 @IsTest static void std013(){System.runAs(stdu()){go(65);}}
 @IsTest static void std014(){System.runAs(stdu()){go(70);}}
 @IsTest static void std015(){System.runAs(stdu()){go(75);}}
 @IsTest static void std016(){System.runAs(stdu()){go(80);}}
 @IsTest static void std017(){System.runAs(stdu()){go(85);}}
 @IsTest static void std018(){System.runAs(stdu()){go(90);}}
 @IsTest static void std019(){System.runAs(stdu()){go(95);}}
 @IsTest static void std020(){System.runAs(stdu()){go(100);}}
 @IsTest static void std021(){System.runAs(stdu()){go(105);}}
 @IsTest static void std022(){System.runAs(stdu()){go(110);}}
 @IsTest static void std023(){System.runAs(stdu()){go(115);}}
 @IsTest static void std024(){System.runAs(stdu()){go(120);}}
 @IsTest static void ras000(){System.runAs(reader()){go(0);}}
 @IsTest static void ras001(){System.runAs(reader()){go(5);}}
 @IsTest static void ras002(){System.runAs(reader()){go(10);}}
 @IsTest static void ras003(){System.runAs(reader()){go(15);}}
 @IsTest static void ras004(){System.runAs(reader()){go(20);}}
 @IsTest static void ras005(){System.runAs(reader()){go(25);}}
 @IsTest static void ras006(){System.runAs(reader()){go(30);}}
 @IsTest static void ras007(){System.runAs(reader()){go(35);}}
 @IsTest static void ras008(){System.runAs(reader()){go(40);}}
 @IsTest static void ras009(){System.runAs(reader()){go(45);}}
 @IsTest static void ras010(){System.runAs(reader()){go(50);}}
 @IsTest static void ras011(){System.runAs(reader()){go(55);}}
 @IsTest static void ras012(){System.runAs(reader()){go(60);}}
 @IsTest static void ras013(){System.runAs(reader()){go(65);}}
 @IsTest static void ras014(){System.runAs(reader()){go(70);}}
 @IsTest static void ras015(){System.runAs(reader()){go(75);}}
 @IsTest static void ras016(){System.runAs(reader()){go(80);}}
 @IsTest static void ras017(){System.runAs(reader()){go(85);}}
 @IsTest static void ras018(){System.runAs(reader()){go(90);}}
 @IsTest static void ras019(){System.runAs(reader()){go(95);}}
 @IsTest static void ras020(){System.runAs(reader()){go(100);}}
 @IsTest static void ras021(){System.runAs(reader()){go(105);}}
 @IsTest static void ras022(){System.runAs(reader()){go(110);}}
 @IsTest static void ras023(){System.runAs(reader()){go(115);}}
 @IsTest static void ras024(){System.runAs(reader()){go(120);}}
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
 @IsTest static void nor010(){go(50);}
 @IsTest static void nor011(){go(55);}
 @IsTest static void nor012(){go(60);}
 @IsTest static void nor013(){go(65);}
 @IsTest static void nor014(){go(70);}
 @IsTest static void nor015(){go(75);}
 @IsTest static void nor016(){go(80);}
 @IsTest static void nor017(){go(85);}
 @IsTest static void nor018(){go(90);}
 @IsTest static void nor019(){go(95);}
 @IsTest static void nor020(){go(100);}
 @IsTest static void nor021(){go(105);}
 @IsTest static void nor022(){go(110);}
 @IsTest static void nor023(){go(115);}
 @IsTest static void nor024(){go(120);}
}
