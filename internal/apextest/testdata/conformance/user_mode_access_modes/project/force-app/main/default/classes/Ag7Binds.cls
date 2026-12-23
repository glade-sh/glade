@IsTest(SeeAllData=false)
private without sharing class Ag7Binds {

 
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
 private static String rows(List<SObject> r){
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
  V35IaP__c p=new V35IaP__c(Name='p1',POk__c='a',PD1__c='b',PD2__c='c');insert as system p;
  V35IaX__c x=new V35IaX__c(Name='x1',XOk__c='a',XD__c='b');insert as system x;
  V35Ia__c r=new V35Ia__c(Name='ia1',Ok1__c='a',Ok2__c='b',Ok3__c='c',D1__c='d1',D2__c='d2',D3__c='d3',D4__c='d4',D5__c='d5',OkNum__c=1,DNum__c=2,OkDate__c=Date.today(),DDate__c=Date.today(),Parent__c=p.Id,DParent__c=p.Id,XRef__c=x.Id);insert as system r;
  insert as system new V35IaC__c(Name='c1',Ia__c=r.Id,COk__c='a',CD1__c='b',CD2__c='c');
  Account top=new Account(Name='v35ia top',AnnualRevenue=10);insert as system top;
  Account mid=new Account(Name='v35ia mid',AnnualRevenue=10,ParentId=top.Id);insert as system mid;
  Account a=new Account(Name='v35ia child',AccountNumber='n',AnnualRevenue=10,Description='d',Phone='1',ParentId=mid.Id);insert as system a;
  Opportunity op=new Opportunity(Name='v35ia opp',StageName='Prospecting',CloseDate=Date.today(),Amount=5,NextStep='n',LeadSource='Web',Description='d',AccountId=a.Id);insert as system op;
  insert as system new Task(Subject='v35ia task',Description='d',WhatId=a.Id,OwnerId=reader().Id);
 }
 @IsTest static void m00(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('sum_wb='+rows(Database.queryWithBinds('SELECT SUM(DNum__c) t FROM V35Ia__c',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('sum_wb='+obs(e)); }
   try{ o.add('oksum_wb='+rows(Database.queryWithBinds('SELECT SUM(OkNum__c) t FROM V35Ia__c',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('oksum_wb='+obs(e)); }
   try{ o.add('hav_wb='+rows(Database.queryWithBinds('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c GROUP BY Ok1__c HAVING SUM(DNum__c) > 1',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('hav_wb='+obs(e)); }
   try{ o.add('okhav_wb='+rows(Database.queryWithBinds('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c GROUP BY Ok1__c HAVING SUM(OkNum__c) > 0',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('okhav_wb='+obs(e)); }
   try{ o.add('grp_wb='+rows(Database.queryWithBinds('SELECT COUNT(Id) c FROM V35Ia__c GROUP BY D1__c',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('grp_wb='+obs(e)); }
   try{ o.add('okgrp_wb='+rows(Database.queryWithBinds('SELECT COUNT(Id) c FROM V35Ia__c GROUP BY Ok1__c',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('okgrp_wb='+obs(e)); }
   try{ o.add('roll_wb='+rows(Database.queryWithBinds('SELECT COUNT(Id) c FROM V35Ia__c GROUP BY ROLLUP(D1__c)',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('roll_wb='+obs(e)); }
   try{ o.add('fmt_wb='+rows(Database.queryWithBinds('SELECT Id, FORMAT(DNum__c) f FROM V35Ia__c WHERE Id IN :ids',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('fmt_wb='+obs(e)); }
   try{ o.add('okfmt_wb='+rows(Database.queryWithBinds('SELECT Id, FORMAT(OkNum__c) f FROM V35Ia__c WHERE Id IN :ids',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('okfmt_wb='+obs(e)); }
   try{ o.add('rel_wb='+rows(Database.queryWithBinds('SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('rel_wb='+obs(e)); }
   try{ o.add('okrel_wb='+rows(Database.queryWithBinds('SELECT Id, Parent__r.POk__c FROM V35Ia__c WHERE Id IN :ids',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('okrel_wb='+obs(e)); }
   try{ o.add('relw_wb='+rows(Database.queryWithBinds('SELECT Id FROM V35Ia__c WHERE Parent__r.PD1__c = \'x\'',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('relw_wb='+obs(e)); }
   try{ o.add('semi_wb='+rows(Database.queryWithBinds('SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE PD1__c = \'x\')',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('semi_wb='+obs(e)); }
   try{ o.add('oksemi_wb='+rows(Database.queryWithBinds('SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE POk__c = \'a\')',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('oksemi_wb='+obs(e)); }
   try{ o.add('sel_wb='+rows(Database.queryWithBinds('SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('sel_wb='+obs(e)); }
   try{ o.add('oksel_wb='+rows(Database.queryWithBinds('SELECT Id, Ok1__c FROM V35Ia__c WHERE Id IN :ids',b,AccessLevel.USER_MODE))); }catch(Exception e){ o.add('oksel_wb='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
}
