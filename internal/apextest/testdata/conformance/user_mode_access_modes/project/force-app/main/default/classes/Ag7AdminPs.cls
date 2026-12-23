@IsTest(SeeAllData=false)
private without sharing class Ag7AdminPs {

 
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
  System.runAs(new User(Id=UserInfo.getUserId())){insert as system new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(),PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='V35IaReader' WITH SYSTEM_MODE].Id);}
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
   try{ List<SObject> r=[SELECT SUM(DNum__c) t FROM V35Ia__c WITH USER_MODE]; o.add('sum_us='+rows(r)); }catch(Exception e){ o.add('sum_us='+obs(e)); }
   try{ o.add('sum_uq='+rows(Database.query('SELECT SUM(DNum__c) t FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('sum_uq='+obs(e)); }
   try{ o.add('sum_ua='+rows(Database.query('SELECT SUM(DNum__c) t FROM V35Ia__c',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('sum_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT SUM(DNum__c) t FROM V35Ia__c WITH SECURITY_ENFORCED]; o.add('sum_es='+rows(r)); }catch(Exception e){ o.add('sum_es='+obs(e)); }
   try{ o.add('sum_eq='+rows(Database.query('SELECT SUM(DNum__c) t FROM V35Ia__c WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('sum_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT SUM(OkNum__c) t FROM V35Ia__c WITH USER_MODE]; o.add('oksum_us='+rows(r)); }catch(Exception e){ o.add('oksum_us='+obs(e)); }
   try{ o.add('oksum_uq='+rows(Database.query('SELECT SUM(OkNum__c) t FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('oksum_uq='+obs(e)); }
   try{ o.add('oksum_ua='+rows(Database.query('SELECT SUM(OkNum__c) t FROM V35Ia__c',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('oksum_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT SUM(OkNum__c) t FROM V35Ia__c WITH SECURITY_ENFORCED]; o.add('oksum_es='+rows(r)); }catch(Exception e){ o.add('oksum_es='+obs(e)); }
   try{ o.add('oksum_eq='+rows(Database.query('SELECT SUM(OkNum__c) t FROM V35Ia__c WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('oksum_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c HAVING SUM(DNum__c) > 1]; o.add('hav_us='+rows(r)); }catch(Exception e){ o.add('hav_us='+obs(e)); }
   try{ o.add('hav_uq='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c HAVING SUM(DNum__c) > 1'))); }catch(Exception e){ o.add('hav_uq='+obs(e)); }
   try{ o.add('hav_ua='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c GROUP BY Ok1__c HAVING SUM(DNum__c) > 1',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('hav_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY Ok1__c HAVING SUM(DNum__c) > 1]; o.add('hav_es='+rows(r)); }catch(Exception e){ o.add('hav_es='+obs(e)); }
   try{ o.add('hav_eq='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY Ok1__c HAVING SUM(DNum__c) > 1'))); }catch(Exception e){ o.add('hav_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c HAVING SUM(OkNum__c) > 0]; o.add('okhav_us='+rows(r)); }catch(Exception e){ o.add('okhav_us='+obs(e)); }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m01(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
   try{ o.add('okhav_uq='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c HAVING SUM(OkNum__c) > 0'))); }catch(Exception e){ o.add('okhav_uq='+obs(e)); }
   try{ o.add('okhav_ua='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c GROUP BY Ok1__c HAVING SUM(OkNum__c) > 0',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('okhav_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY Ok1__c HAVING SUM(OkNum__c) > 0]; o.add('okhav_es='+rows(r)); }catch(Exception e){ o.add('okhav_es='+obs(e)); }
   try{ o.add('okhav_eq='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY Ok1__c HAVING SUM(OkNum__c) > 0'))); }catch(Exception e){ o.add('okhav_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY D1__c]; o.add('grp_us='+rows(r)); }catch(Exception e){ o.add('grp_us='+obs(e)); }
   try{ o.add('grp_uq='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY D1__c'))); }catch(Exception e){ o.add('grp_uq='+obs(e)); }
   try{ o.add('grp_ua='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c GROUP BY D1__c',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('grp_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY D1__c]; o.add('grp_es='+rows(r)); }catch(Exception e){ o.add('grp_es='+obs(e)); }
   try{ o.add('grp_eq='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY D1__c'))); }catch(Exception e){ o.add('grp_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c]; o.add('okgrp_us='+rows(r)); }catch(Exception e){ o.add('okgrp_us='+obs(e)); }
   try{ o.add('okgrp_uq='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('okgrp_uq='+obs(e)); }
   try{ o.add('okgrp_ua='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c GROUP BY Ok1__c',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('okgrp_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY Ok1__c]; o.add('okgrp_es='+rows(r)); }catch(Exception e){ o.add('okgrp_es='+obs(e)); }
   try{ o.add('okgrp_eq='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY Ok1__c'))); }catch(Exception e){ o.add('okgrp_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY ROLLUP(D1__c)]; o.add('roll_us='+rows(r)); }catch(Exception e){ o.add('roll_us='+obs(e)); }
   try{ o.add('roll_uq='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY ROLLUP(D1__c)'))); }catch(Exception e){ o.add('roll_uq='+obs(e)); }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m02(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
   try{ o.add('roll_ua='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c GROUP BY ROLLUP(D1__c)',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('roll_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY ROLLUP(D1__c)]; o.add('roll_es='+rows(r)); }catch(Exception e){ o.add('roll_es='+obs(e)); }
   try{ o.add('roll_eq='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY ROLLUP(D1__c)'))); }catch(Exception e){ o.add('roll_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, FORMAT(DNum__c) f FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('fmt_us='+rows(r)); }catch(Exception e){ o.add('fmt_us='+obs(e)); }
   try{ o.add('fmt_uq='+rows(Database.query('SELECT Id, FORMAT(DNum__c) f FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('fmt_uq='+obs(e)); }
   try{ o.add('fmt_ua='+rows(Database.query('SELECT Id, FORMAT(DNum__c) f FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('fmt_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, FORMAT(DNum__c) f FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED]; o.add('fmt_es='+rows(r)); }catch(Exception e){ o.add('fmt_es='+obs(e)); }
   try{ o.add('fmt_eq='+rows(Database.query('SELECT Id, FORMAT(DNum__c) f FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('fmt_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, FORMAT(OkNum__c) f FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('okfmt_us='+rows(r)); }catch(Exception e){ o.add('okfmt_us='+obs(e)); }
   try{ o.add('okfmt_uq='+rows(Database.query('SELECT Id, FORMAT(OkNum__c) f FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('okfmt_uq='+obs(e)); }
   try{ o.add('okfmt_ua='+rows(Database.query('SELECT Id, FORMAT(OkNum__c) f FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('okfmt_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, FORMAT(OkNum__c) f FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED]; o.add('okfmt_es='+rows(r)); }catch(Exception e){ o.add('okfmt_es='+obs(e)); }
   try{ o.add('okfmt_eq='+rows(Database.query('SELECT Id, FORMAT(OkNum__c) f FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('okfmt_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('rel_us='+rows(r)); }catch(Exception e){ o.add('rel_us='+obs(e)); }
   try{ o.add('rel_uq='+rows(Database.query('SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('rel_uq='+obs(e)); }
   try{ o.add('rel_ua='+rows(Database.query('SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('rel_ua='+obs(e)); }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m03(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
   try{ List<SObject> r=[SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED]; o.add('rel_es='+rows(r)); }catch(Exception e){ o.add('rel_es='+obs(e)); }
   try{ o.add('rel_eq='+rows(Database.query('SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('rel_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, Parent__r.POk__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('okrel_us='+rows(r)); }catch(Exception e){ o.add('okrel_us='+obs(e)); }
   try{ o.add('okrel_uq='+rows(Database.query('SELECT Id, Parent__r.POk__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('okrel_uq='+obs(e)); }
   try{ o.add('okrel_ua='+rows(Database.query('SELECT Id, Parent__r.POk__c FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('okrel_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, Parent__r.POk__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED]; o.add('okrel_es='+rows(r)); }catch(Exception e){ o.add('okrel_es='+obs(e)); }
   try{ o.add('okrel_eq='+rows(Database.query('SELECT Id, Parent__r.POk__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('okrel_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c WHERE Parent__r.PD1__c = 'x' WITH USER_MODE]; o.add('relw_us='+rows(r)); }catch(Exception e){ o.add('relw_us='+obs(e)); }
   try{ o.add('relw_uq='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Parent__r.PD1__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('relw_uq='+obs(e)); }
   try{ o.add('relw_ua='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Parent__r.PD1__c = \'x\'',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('relw_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c WHERE Parent__r.PD1__c = 'x' WITH SECURITY_ENFORCED]; o.add('relw_es='+rows(r)); }catch(Exception e){ o.add('relw_es='+obs(e)); }
   try{ o.add('relw_eq='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Parent__r.PD1__c = \'x\' WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('relw_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE PD1__c = 'x') WITH USER_MODE]; o.add('semi_us='+rows(r)); }catch(Exception e){ o.add('semi_us='+obs(e)); }
   try{ o.add('semi_uq='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE PD1__c = \'x\') WITH USER_MODE'))); }catch(Exception e){ o.add('semi_uq='+obs(e)); }
   try{ o.add('semi_ua='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE PD1__c = \'x\')',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('semi_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE PD1__c = 'x') WITH SECURITY_ENFORCED]; o.add('semi_es='+rows(r)); }catch(Exception e){ o.add('semi_es='+obs(e)); }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m04(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
   try{ o.add('semi_eq='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE PD1__c = \'x\') WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('semi_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE POk__c = 'a') WITH USER_MODE]; o.add('oksemi_us='+rows(r)); }catch(Exception e){ o.add('oksemi_us='+obs(e)); }
   try{ o.add('oksemi_uq='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE POk__c = \'a\') WITH USER_MODE'))); }catch(Exception e){ o.add('oksemi_uq='+obs(e)); }
   try{ o.add('oksemi_ua='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE POk__c = \'a\')',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('oksemi_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE POk__c = 'a') WITH SECURITY_ENFORCED]; o.add('oksemi_es='+rows(r)); }catch(Exception e){ o.add('oksemi_es='+obs(e)); }
   try{ o.add('oksemi_eq='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE POk__c = \'a\') WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('oksemi_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('sel_us='+rows(r)); }catch(Exception e){ o.add('sel_us='+obs(e)); }
   try{ o.add('sel_uq='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('sel_uq='+obs(e)); }
   try{ o.add('sel_ua='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('sel_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED]; o.add('sel_es='+rows(r)); }catch(Exception e){ o.add('sel_es='+obs(e)); }
   try{ o.add('sel_eq='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('sel_eq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, Ok1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('oksel_us='+rows(r)); }catch(Exception e){ o.add('oksel_us='+obs(e)); }
   try{ o.add('oksel_uq='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('oksel_uq='+obs(e)); }
   try{ o.add('oksel_ua='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('oksel_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, Ok1__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED]; o.add('oksel_es='+rows(r)); }catch(Exception e){ o.add('oksel_es='+obs(e)); }
   try{ o.add('oksel_eq='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('oksel_eq='+obs(e)); }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m05(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
   try{ o.add('nm_uq='+rows(Database.query('SELECT Id, Name FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('nm_uq='+obs(e)); }
   try{ o.add('max_uq='+rows(Database.query('SELECT MAX(Name) t FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('max_uq='+obs(e)); }
   try{ o.add('relmax_eq='+rows(Database.query('SELECT MAX(Parent__r.POk__c) t FROM V35Ia__c WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('relmax_eq='+obs(e)); }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
}
