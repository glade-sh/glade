@IsTest(SeeAllData=false)
private without sharing class Ag7Rc {

 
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
  'V35IaC__c:Ia__r.D1__c','V35IaC__c:Ia__r.Ok1__c','V35IaC__c:Ia__r.DParent__r.POk__c','V35IaC__c:Ia__r.Parent__r.CreatedBy.Name',
  'V35IaC__c:Ia__r.Parent__r.Name','V35IaC__c:Ia__r.Parent__r.PD1__c','V35IaC__c:Ia__r.Parent__r.POk__c','V35IaC__c:Ia__r.XRef__r.XOk__c',
  'V35IaM__c:Master__r.Name','V35IaM__c:Master__r.POk__c','V35IaM__c:Master__r.PD1__c','V35Ia__c:D1__c',
  'V35Ia__c:DNum__c','V35Ia__c:DParent__c','V35Ia__c:Ok1__c','V35Ia__c:Parent__c',
  'V35Ia__c:V35Ia__c.D1__c','V35Ia__c:DParent__r.Name','V35Ia__c:DParent__r.POk__c','V35Ia__c:DParent__r.Id',
  'V35Ia__c:Parent__r.Auto__c','V35Ia__c:Parent__r.Chk__c','V35Ia__c:Parent__r.Must__c','V35Ia__c:Parent__r.FNo__c',
  'V35Ia__c:Parent__r.FOk__c','V35Ia__c:Parent__r.Name','V35Ia__c:Parent__r.Id','V35Ia__c:Parent__r.PD1__c',
  'V35Ia__c:Parent__r.POk__c','V35Ia__c:Parent__r.OwnerId','V35Ia__c:Parent__r.CreatedById','V35Ia__c:Parent__r.CreatedDate',
  'V35Ia__c:Parent__r.LastModifiedDate','V35Ia__c:Parent__r.CreatedBy.Name','V35Ia__c:Parent__r.CreatedBy.Email','V35Ia__c:Parent__r.Owner.Name',
  'V35Ia__c:XRef__r.Name','V35Ia__c:XRef__r.Id','V35Ia__c:CreatedBy.Profile.Name','V35Ia__c:CreatedBy.UserRole.Name',
  'V35Ia__c:Owner.Name','V35Ia__c:Owner.Email','V35Ia__c:Owner.Type','V35Ia__c:Owner.Id',
  'Account:AnnualRevenue','Account:Owner.Name','Account:Owner.Profile.Name','Account:CreatedBy.Name',
  'Account:CreatedBy.Profile.Name','Account:RecordType.Name','Opportunity:Account.Name','Opportunity:Account.AnnualRevenue',
  'Opportunity:Account.Parent.AnnualRevenue','Opportunity:Owner.Name','User:Profile.Name','User:UserRole.Name',
  'User:Profile.UserLicense.Name','Contact:Account.Name','Contact:Owner.Name','Case:Owner.Name',
  'ContactPointEmail:Parent.Name','Attachment:Parent.Name','Event:What.Name','Task:What.Name',
  'Task:What.Type','Task:Who.Name'
 };
 private static void ask(List<String> o,String k,String q){try{List<SObject> r=Database.query(q);o.add(k+'=ok');}catch(Exception e){o.add(k+'='+obs(e));}}
 private static void go(Integer start){
  List<String> o=new List<String>();
  for(Integer i=start;i<start+2&&i<PATHS.size();i++){
   List<String> x=PATHS[i].split(':');String b=x[0]+'.'+x[1]+' ',f=x[1],s=x[0];
   Boolean num=f.endsWith('Date')||f.endsWith('AnnualRevenue')||f.endsWith('DNum__c');
   ask(o,b+'sel','SELECT Id, '+f+' FROM '+s+' WITH SECURITY_ENFORCED LIMIT 1');
   if(!f.endsWith('Chk__c'))ask(o,b+'cnt','SELECT '+(num?'MAX(':'COUNT(')+f+') t FROM '+s+' WITH SECURITY_ENFORCED');
   if(s!='Attachment')ask(o,b+'whr','SELECT Id FROM '+s+' WHERE '+f+' != null WITH SECURITY_ENFORCED LIMIT 1');
   ask(o,b+'ord','SELECT Id FROM '+s+' WITH SECURITY_ENFORCED ORDER BY '+f+' LIMIT 1');
   if(!num&&!f.contains('FOk')&&!f.contains('FNo')){
    ask(o,b+'grp','SELECT COUNT(Id) t FROM '+s+' WITH SECURITY_ENFORCED GROUP BY '+f+' LIMIT 1');
    ask(o,b+'grpsel','SELECT '+f+', COUNT(Id) t FROM '+s+' WITH SECURITY_ENFORCED GROUP BY '+f+' LIMIT 1');
   }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void std000(){System.runAs(stdu()){go(0);}}
 @IsTest static void std001(){System.runAs(stdu()){go(2);}}
 @IsTest static void std002(){System.runAs(stdu()){go(4);}}
 @IsTest static void std003(){System.runAs(stdu()){go(6);}}
 @IsTest static void std004(){System.runAs(stdu()){go(8);}}
 @IsTest static void std005(){System.runAs(stdu()){go(10);}}
 @IsTest static void std006(){System.runAs(stdu()){go(12);}}
 @IsTest static void std007(){System.runAs(stdu()){go(14);}}
 @IsTest static void std008(){System.runAs(stdu()){go(16);}}
 @IsTest static void std009(){System.runAs(stdu()){go(18);}}
 @IsTest static void std010(){System.runAs(stdu()){go(20);}}
 @IsTest static void std011(){System.runAs(stdu()){go(22);}}
 @IsTest static void std012(){System.runAs(stdu()){go(24);}}
 @IsTest static void std013(){System.runAs(stdu()){go(26);}}
 @IsTest static void std014(){System.runAs(stdu()){go(28);}}
 @IsTest static void std015(){System.runAs(stdu()){go(30);}}
 @IsTest static void std016(){System.runAs(stdu()){go(32);}}
 @IsTest static void std017(){System.runAs(stdu()){go(34);}}
 @IsTest static void std018(){System.runAs(stdu()){go(36);}}
 @IsTest static void std019(){System.runAs(stdu()){go(38);}}
 @IsTest static void std020(){System.runAs(stdu()){go(40);}}
 @IsTest static void std021(){System.runAs(stdu()){go(42);}}
 @IsTest static void std022(){System.runAs(stdu()){go(44);}}
 @IsTest static void std023(){System.runAs(stdu()){go(46);}}
 @IsTest static void std024(){System.runAs(stdu()){go(48);}}
 @IsTest static void std025(){System.runAs(stdu()){go(50);}}
 @IsTest static void std026(){System.runAs(stdu()){go(52);}}
 @IsTest static void std027(){System.runAs(stdu()){go(54);}}
 @IsTest static void std028(){System.runAs(stdu()){go(56);}}
 @IsTest static void std029(){System.runAs(stdu()){go(58);}}
 @IsTest static void std030(){System.runAs(stdu()){go(60);}}
 @IsTest static void std031(){System.runAs(stdu()){go(62);}}
 @IsTest static void std032(){System.runAs(stdu()){go(64);}}
 @IsTest static void ras000(){System.runAs(reader()){go(0);}}
 @IsTest static void ras001(){System.runAs(reader()){go(2);}}
 @IsTest static void ras002(){System.runAs(reader()){go(4);}}
 @IsTest static void ras003(){System.runAs(reader()){go(6);}}
 @IsTest static void ras004(){System.runAs(reader()){go(8);}}
 @IsTest static void ras005(){System.runAs(reader()){go(10);}}
 @IsTest static void ras006(){System.runAs(reader()){go(12);}}
 @IsTest static void ras007(){System.runAs(reader()){go(14);}}
 @IsTest static void ras008(){System.runAs(reader()){go(16);}}
 @IsTest static void ras009(){System.runAs(reader()){go(18);}}
 @IsTest static void ras010(){System.runAs(reader()){go(20);}}
 @IsTest static void ras011(){System.runAs(reader()){go(22);}}
 @IsTest static void ras012(){System.runAs(reader()){go(24);}}
 @IsTest static void ras013(){System.runAs(reader()){go(26);}}
 @IsTest static void ras014(){System.runAs(reader()){go(28);}}
 @IsTest static void ras015(){System.runAs(reader()){go(30);}}
 @IsTest static void ras016(){System.runAs(reader()){go(32);}}
 @IsTest static void ras017(){System.runAs(reader()){go(34);}}
 @IsTest static void ras018(){System.runAs(reader()){go(36);}}
 @IsTest static void ras019(){System.runAs(reader()){go(38);}}
 @IsTest static void ras020(){System.runAs(reader()){go(40);}}
 @IsTest static void ras021(){System.runAs(reader()){go(42);}}
 @IsTest static void ras022(){System.runAs(reader()){go(44);}}
 @IsTest static void ras023(){System.runAs(reader()){go(46);}}
 @IsTest static void ras024(){System.runAs(reader()){go(48);}}
 @IsTest static void ras025(){System.runAs(reader()){go(50);}}
 @IsTest static void ras026(){System.runAs(reader()){go(52);}}
 @IsTest static void ras027(){System.runAs(reader()){go(54);}}
 @IsTest static void ras028(){System.runAs(reader()){go(56);}}
 @IsTest static void ras029(){System.runAs(reader()){go(58);}}
 @IsTest static void ras030(){System.runAs(reader()){go(60);}}
 @IsTest static void ras031(){System.runAs(reader()){go(62);}}
 @IsTest static void ras032(){System.runAs(reader()){go(64);}}
 @IsTest static void nor000(){go(0);}
 @IsTest static void nor001(){go(2);}
 @IsTest static void nor002(){go(4);}
 @IsTest static void nor003(){go(6);}
 @IsTest static void nor004(){go(8);}
 @IsTest static void nor005(){go(10);}
 @IsTest static void nor006(){go(12);}
 @IsTest static void nor007(){go(14);}
 @IsTest static void nor008(){go(16);}
 @IsTest static void nor009(){go(18);}
 @IsTest static void nor010(){go(20);}
 @IsTest static void nor011(){go(22);}
 @IsTest static void nor012(){go(24);}
 @IsTest static void nor013(){go(26);}
 @IsTest static void nor014(){go(28);}
 @IsTest static void nor015(){go(30);}
 @IsTest static void nor016(){go(32);}
 @IsTest static void nor017(){go(34);}
 @IsTest static void nor018(){go(36);}
 @IsTest static void nor019(){go(38);}
 @IsTest static void nor020(){go(40);}
 @IsTest static void nor021(){go(42);}
 @IsTest static void nor022(){go(44);}
 @IsTest static void nor023(){go(46);}
 @IsTest static void nor024(){go(48);}
 @IsTest static void nor025(){go(50);}
 @IsTest static void nor026(){go(52);}
 @IsTest static void nor027(){go(54);}
 @IsTest static void nor028(){go(56);}
 @IsTest static void nor029(){go(58);}
 @IsTest static void nor030(){go(60);}
 @IsTest static void nor031(){go(62);}
 @IsTest static void nor032(){go(64);}
}
