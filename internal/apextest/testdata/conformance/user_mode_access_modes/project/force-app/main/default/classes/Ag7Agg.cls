@IsTest(SeeAllData=false)
private without sharing class Ag7Agg {

 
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
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ List<SObject> r=[SELECT COUNT(D1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('cnt_us='+rows(r)); }catch(Exception e){ o.add('cnt_us='+obs(e)); }
   try{ o.add('cnt_uq='+rows(Database.query('SELECT COUNT(D1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('cnt_uq='+obs(e)); }
   try{ o.add('cnt_ua='+rows(Database.query('SELECT COUNT(D1__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('cnt_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, COUNT(D1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c]; o.add('cnt_gs='+rows(r)); }catch(Exception e){ o.add('cnt_gs='+obs(e)); }
   try{ o.add('cnt_gq='+rows(Database.query('SELECT Ok1__c, COUNT(D1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('cnt_gq='+obs(e)); }
   try{ o.add('cnt_nq='+rows(Database.query('SELECT COUNT(D1__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('cnt_nq='+obs(e)); }
   try{ o.add('cnt_bq='+rows(Database.query('SELECT COUNT(D1__c) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('cnt_bq='+obs(e)); }
   try{ List<SObject> r=[SELECT SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('sum_us='+rows(r)); }catch(Exception e){ o.add('sum_us='+obs(e)); }
   try{ o.add('sum_uq='+rows(Database.query('SELECT SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('sum_uq='+obs(e)); }
   try{ o.add('sum_ua='+rows(Database.query('SELECT SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('sum_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c]; o.add('sum_gs='+rows(r)); }catch(Exception e){ o.add('sum_gs='+obs(e)); }
   try{ o.add('sum_gq='+rows(Database.query('SELECT Ok1__c, SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('sum_gq='+obs(e)); }
   try{ o.add('sum_nq='+rows(Database.query('SELECT SUM(DNum__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('sum_nq='+obs(e)); }
   try{ o.add('sum_bq='+rows(Database.query('SELECT SUM(DNum__c) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('sum_bq='+obs(e)); }
   try{ List<SObject> r=[SELECT AVG(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('avg_us='+rows(r)); }catch(Exception e){ o.add('avg_us='+obs(e)); }
   try{ o.add('avg_uq='+rows(Database.query('SELECT AVG(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('avg_uq='+obs(e)); }
   try{ o.add('avg_ua='+rows(Database.query('SELECT AVG(DNum__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('avg_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, AVG(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c]; o.add('avg_gs='+rows(r)); }catch(Exception e){ o.add('avg_gs='+obs(e)); }
   try{ o.add('avg_gq='+rows(Database.query('SELECT Ok1__c, AVG(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('avg_gq='+obs(e)); }
   try{ o.add('avg_nq='+rows(Database.query('SELECT AVG(DNum__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('avg_nq='+obs(e)); }
   try{ o.add('avg_bq='+rows(Database.query('SELECT AVG(DNum__c) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('avg_bq='+obs(e)); }
   try{ List<SObject> r=[SELECT MIN(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('min_us='+rows(r)); }catch(Exception e){ o.add('min_us='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m01(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ o.add('min_uq='+rows(Database.query('SELECT MIN(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('min_uq='+obs(e)); }
   try{ o.add('min_ua='+rows(Database.query('SELECT MIN(DNum__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('min_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, MIN(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c]; o.add('min_gs='+rows(r)); }catch(Exception e){ o.add('min_gs='+obs(e)); }
   try{ o.add('min_gq='+rows(Database.query('SELECT Ok1__c, MIN(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('min_gq='+obs(e)); }
   try{ o.add('min_nq='+rows(Database.query('SELECT MIN(DNum__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('min_nq='+obs(e)); }
   try{ o.add('min_bq='+rows(Database.query('SELECT MIN(DNum__c) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('min_bq='+obs(e)); }
   try{ List<SObject> r=[SELECT MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('max_us='+rows(r)); }catch(Exception e){ o.add('max_us='+obs(e)); }
   try{ o.add('max_uq='+rows(Database.query('SELECT MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('max_uq='+obs(e)); }
   try{ o.add('max_ua='+rows(Database.query('SELECT MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('max_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c]; o.add('max_gs='+rows(r)); }catch(Exception e){ o.add('max_gs='+obs(e)); }
   try{ o.add('max_gq='+rows(Database.query('SELECT Ok1__c, MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('max_gq='+obs(e)); }
   try{ o.add('max_nq='+rows(Database.query('SELECT MAX(DNum__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('max_nq='+obs(e)); }
   try{ o.add('max_bq='+rows(Database.query('SELECT MAX(DNum__c) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('max_bq='+obs(e)); }
   try{ List<SObject> r=[SELECT COUNT_DISTINCT(D1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('cd_us='+rows(r)); }catch(Exception e){ o.add('cd_us='+obs(e)); }
   try{ o.add('cd_uq='+rows(Database.query('SELECT COUNT_DISTINCT(D1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('cd_uq='+obs(e)); }
   try{ o.add('cd_ua='+rows(Database.query('SELECT COUNT_DISTINCT(D1__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('cd_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, COUNT_DISTINCT(D1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c]; o.add('cd_gs='+rows(r)); }catch(Exception e){ o.add('cd_gs='+obs(e)); }
   try{ o.add('cd_gq='+rows(Database.query('SELECT Ok1__c, COUNT_DISTINCT(D1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('cd_gq='+obs(e)); }
   try{ o.add('cd_nq='+rows(Database.query('SELECT COUNT_DISTINCT(D1__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('cd_nq='+obs(e)); }
   try{ o.add('cd_bq='+rows(Database.query('SELECT COUNT_DISTINCT(D1__c) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('cd_bq='+obs(e)); }
   try{ List<SObject> r=[SELECT MIN(DDate__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('mind_us='+rows(r)); }catch(Exception e){ o.add('mind_us='+obs(e)); }
   try{ o.add('mind_uq='+rows(Database.query('SELECT MIN(DDate__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('mind_uq='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m02(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ o.add('mind_ua='+rows(Database.query('SELECT MIN(DDate__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('mind_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, MIN(DDate__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c]; o.add('mind_gs='+rows(r)); }catch(Exception e){ o.add('mind_gs='+obs(e)); }
   try{ o.add('mind_gq='+rows(Database.query('SELECT Ok1__c, MIN(DDate__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('mind_gq='+obs(e)); }
   try{ o.add('mind_nq='+rows(Database.query('SELECT MIN(DDate__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('mind_nq='+obs(e)); }
   try{ o.add('mind_bq='+rows(Database.query('SELECT MIN(DDate__c) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('mind_bq='+obs(e)); }
   try{ List<SObject> r=[SELECT COUNT(Ok1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('okcnt_us='+rows(r)); }catch(Exception e){ o.add('okcnt_us='+obs(e)); }
   try{ o.add('okcnt_uq='+rows(Database.query('SELECT COUNT(Ok1__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('okcnt_uq='+obs(e)); }
   try{ o.add('okcnt_ua='+rows(Database.query('SELECT COUNT(Ok1__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('okcnt_ua='+obs(e)); }
   try{ o.add('okcnt_nq='+rows(Database.query('SELECT COUNT(Ok1__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('okcnt_nq='+obs(e)); }
   try{ o.add('okcnt_bq='+rows(Database.query('SELECT COUNT(Ok1__c) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('okcnt_bq='+obs(e)); }
   try{ List<SObject> r=[SELECT SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('oksum_us='+rows(r)); }catch(Exception e){ o.add('oksum_us='+obs(e)); }
   try{ o.add('oksum_uq='+rows(Database.query('SELECT SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('oksum_uq='+obs(e)); }
   try{ o.add('oksum_ua='+rows(Database.query('SELECT SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('oksum_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c]; o.add('oksum_gs='+rows(r)); }catch(Exception e){ o.add('oksum_gs='+obs(e)); }
   try{ o.add('oksum_gq='+rows(Database.query('SELECT Ok1__c, SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('oksum_gq='+obs(e)); }
   try{ o.add('oksum_nq='+rows(Database.query('SELECT SUM(OkNum__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('oksum_nq='+obs(e)); }
   try{ o.add('oksum_bq='+rows(Database.query('SELECT SUM(OkNum__c) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('oksum_bq='+obs(e)); }
   try{ List<SObject> r=[SELECT COUNT(Id) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE]; o.add('cid_us='+rows(r)); }catch(Exception e){ o.add('cid_us='+obs(e)); }
   try{ o.add('cid_uq='+rows(Database.query('SELECT COUNT(Id) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('cid_uq='+obs(e)); }
   try{ o.add('cid_ua='+rows(Database.query('SELECT COUNT(Id) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.USER_MODE))); }catch(Exception e){ o.add('cid_ua='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, COUNT(Id) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c]; o.add('cid_gs='+rows(r)); }catch(Exception e){ o.add('cid_gs='+obs(e)); }
   try{ o.add('cid_gq='+rows(Database.query('SELECT Ok1__c, COUNT(Id) total FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('cid_gq='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m03(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ o.add('cid_nq='+rows(Database.query('SELECT COUNT(Id) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('cid_nq='+obs(e)); }
   try{ o.add('cid_bq='+rows(Database.query('SELECT COUNT(Id) total FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('cid_bq='+obs(e)); }
   try{ Integer r=[SELECT COUNT() FROM V35Ia__c WITH USER_MODE]; o.add('c0_us=ok '+r); }catch(Exception e){ o.add('c0_us='+obs(e)); }
   try{ o.add('c0_uq=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WITH USER_MODE')); }catch(Exception e){ o.add('c0_uq='+obs(e)); }
   try{ o.add('c0_ua=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c',AccessLevel.USER_MODE)); }catch(Exception e){ o.add('c0_ua='+obs(e)); }
   try{ Integer r=[SELECT COUNT() FROM V35Ia__c WHERE D1__c = 'd1' WITH USER_MODE]; o.add('cw_us=ok '+r); }catch(Exception e){ o.add('cw_us='+obs(e)); }
   try{ o.add('cw_uq=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WHERE D1__c = \'d1\' WITH USER_MODE')); }catch(Exception e){ o.add('cw_uq='+obs(e)); }
   try{ o.add('cw_ua=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WHERE D1__c = \'d1\'',AccessLevel.USER_MODE)); }catch(Exception e){ o.add('cw_ua='+obs(e)); }
   try{ Integer r=[SELECT COUNT() FROM V35Ia__c WHERE Ok1__c = 'a' WITH USER_MODE]; o.add('cok_us=ok '+r); }catch(Exception e){ o.add('cok_us='+obs(e)); }
   try{ o.add('cok_uq=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WHERE Ok1__c = \'a\' WITH USER_MODE')); }catch(Exception e){ o.add('cok_uq='+obs(e)); }
   try{ o.add('cok_ua=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WHERE Ok1__c = \'a\'',AccessLevel.USER_MODE)); }catch(Exception e){ o.add('cok_ua='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
}
