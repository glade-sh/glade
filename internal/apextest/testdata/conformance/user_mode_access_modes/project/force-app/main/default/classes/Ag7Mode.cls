@IsTest(SeeAllData=false)
private without sharing class Ag7Mode {

 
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
   try{ List<SObject> r=[SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE]; o.add('sel_syss='+rows(r)); }catch(Exception e){ o.add('sel_syss='+obs(e)); }
   try{ o.add('sel_sysq='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE'))); }catch(Exception e){ o.add('sel_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids]; o.add('sel_nones='+rows(r)); }catch(Exception e){ o.add('sel_nones='+obs(e)); }
   try{ o.add('sel_noneq='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids'))); }catch(Exception e){ o.add('sel_noneq='+obs(e)); }
   try{ o.add('sel_seq='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('sel_seq='+obs(e)); }
   try{ o.add('sel_sysa='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('sel_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c WHERE D1__c = 'd1' WITH SYSTEM_MODE]; o.add('whr_syss='+rows(r)); }catch(Exception e){ o.add('whr_syss='+obs(e)); }
   try{ o.add('whr_sysq='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE D1__c = \'d1\' WITH SYSTEM_MODE'))); }catch(Exception e){ o.add('whr_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c WHERE D1__c = 'd1']; o.add('whr_nones='+rows(r)); }catch(Exception e){ o.add('whr_nones='+obs(e)); }
   try{ o.add('whr_noneq='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE D1__c = \'d1\''))); }catch(Exception e){ o.add('whr_noneq='+obs(e)); }
   try{ o.add('whr_seq='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE D1__c = \'d1\' WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('whr_seq='+obs(e)); }
   try{ o.add('whr_sysa='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE D1__c = \'d1\'',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('whr_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT D1__c, COUNT(Id) c FROM V35Ia__c WITH SYSTEM_MODE GROUP BY D1__c]; o.add('grp_syss='+rows(r)); }catch(Exception e){ o.add('grp_syss='+obs(e)); }
   try{ o.add('grp_sysq='+rows(Database.query('SELECT D1__c, COUNT(Id) c FROM V35Ia__c WITH SYSTEM_MODE GROUP BY D1__c'))); }catch(Exception e){ o.add('grp_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT D1__c, COUNT(Id) c FROM V35Ia__c GROUP BY D1__c]; o.add('grp_nones='+rows(r)); }catch(Exception e){ o.add('grp_nones='+obs(e)); }
   try{ o.add('grp_noneq='+rows(Database.query('SELECT D1__c, COUNT(Id) c FROM V35Ia__c GROUP BY D1__c'))); }catch(Exception e){ o.add('grp_noneq='+obs(e)); }
   try{ o.add('grp_seq='+rows(Database.query('SELECT D1__c, COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY D1__c'))); }catch(Exception e){ o.add('grp_seq='+obs(e)); }
   try{ o.add('grp_sysa='+rows(Database.query('SELECT D1__c, COUNT(Id) c FROM V35Ia__c GROUP BY D1__c',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('grp_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH SYSTEM_MODE GROUP BY Ok1__c HAVING SUM(DNum__c) > 1]; o.add('hav_syss='+rows(r)); }catch(Exception e){ o.add('hav_syss='+obs(e)); }
   try{ o.add('hav_sysq='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH SYSTEM_MODE GROUP BY Ok1__c HAVING SUM(DNum__c) > 1'))); }catch(Exception e){ o.add('hav_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c GROUP BY Ok1__c HAVING SUM(DNum__c) > 1]; o.add('hav_nones='+rows(r)); }catch(Exception e){ o.add('hav_nones='+obs(e)); }
   try{ o.add('hav_noneq='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c GROUP BY Ok1__c HAVING SUM(DNum__c) > 1'))); }catch(Exception e){ o.add('hav_noneq='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m01(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ o.add('hav_seq='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH SECURITY_ENFORCED GROUP BY Ok1__c HAVING SUM(DNum__c) > 1'))); }catch(Exception e){ o.add('hav_seq='+obs(e)); }
   try{ o.add('hav_sysa='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c GROUP BY Ok1__c HAVING SUM(DNum__c) > 1',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('hav_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c WITH SYSTEM_MODE ORDER BY D1__c]; o.add('ord_syss='+rows(r)); }catch(Exception e){ o.add('ord_syss='+obs(e)); }
   try{ o.add('ord_sysq='+rows(Database.query('SELECT Id FROM V35Ia__c WITH SYSTEM_MODE ORDER BY D1__c'))); }catch(Exception e){ o.add('ord_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id FROM V35Ia__c ORDER BY D1__c]; o.add('ord_nones='+rows(r)); }catch(Exception e){ o.add('ord_nones='+obs(e)); }
   try{ o.add('ord_noneq='+rows(Database.query('SELECT Id FROM V35Ia__c ORDER BY D1__c'))); }catch(Exception e){ o.add('ord_noneq='+obs(e)); }
   try{ o.add('ord_seq='+rows(Database.query('SELECT Id FROM V35Ia__c WITH SECURITY_ENFORCED ORDER BY D1__c'))); }catch(Exception e){ o.add('ord_seq='+obs(e)); }
   try{ o.add('ord_sysa='+rows(Database.query('SELECT Id FROM V35Ia__c ORDER BY D1__c',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('ord_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE]; o.add('rel_syss='+rows(r)); }catch(Exception e){ o.add('rel_syss='+obs(e)); }
   try{ o.add('rel_sysq='+rows(Database.query('SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE'))); }catch(Exception e){ o.add('rel_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids]; o.add('rel_nones='+rows(r)); }catch(Exception e){ o.add('rel_nones='+obs(e)); }
   try{ o.add('rel_noneq='+rows(Database.query('SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids'))); }catch(Exception e){ o.add('rel_noneq='+obs(e)); }
   try{ o.add('rel_seq='+rows(Database.query('SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('rel_seq='+obs(e)); }
   try{ o.add('rel_sysa='+rows(Database.query('SELECT Id, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('rel_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, (SELECT Id, CD1__c FROM Kids__r) FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE]; o.add('kid_syss='+rows(r)); }catch(Exception e){ o.add('kid_syss='+obs(e)); }
   try{ o.add('kid_sysq='+rows(Database.query('SELECT Id, (SELECT Id, CD1__c FROM Kids__r) FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE'))); }catch(Exception e){ o.add('kid_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, (SELECT Id, CD1__c FROM Kids__r) FROM V35Ia__c WHERE Id IN :ids]; o.add('kid_nones='+rows(r)); }catch(Exception e){ o.add('kid_nones='+obs(e)); }
   try{ o.add('kid_noneq='+rows(Database.query('SELECT Id, (SELECT Id, CD1__c FROM Kids__r) FROM V35Ia__c WHERE Id IN :ids'))); }catch(Exception e){ o.add('kid_noneq='+obs(e)); }
   try{ o.add('kid_seq='+rows(Database.query('SELECT Id, (SELECT Id, CD1__c FROM Kids__r) FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('kid_seq='+obs(e)); }
   try{ o.add('kid_sysa='+rows(Database.query('SELECT Id, (SELECT Id, CD1__c FROM Kids__r) FROM V35Ia__c WHERE Id IN :ids',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('kid_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT Id, XD__c FROM V35IaX__c WITH SYSTEM_MODE]; o.add('obj_syss='+rows(r)); }catch(Exception e){ o.add('obj_syss='+obs(e)); }
   try{ o.add('obj_sysq='+rows(Database.query('SELECT Id, XD__c FROM V35IaX__c WITH SYSTEM_MODE'))); }catch(Exception e){ o.add('obj_sysq='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m02(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ List<SObject> r=[SELECT Id, XD__c FROM V35IaX__c]; o.add('obj_nones='+rows(r)); }catch(Exception e){ o.add('obj_nones='+obs(e)); }
   try{ o.add('obj_noneq='+rows(Database.query('SELECT Id, XD__c FROM V35IaX__c'))); }catch(Exception e){ o.add('obj_noneq='+obs(e)); }
   try{ o.add('obj_seq='+rows(Database.query('SELECT Id, XD__c FROM V35IaX__c WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('obj_seq='+obs(e)); }
   try{ o.add('obj_sysa='+rows(Database.query('SELECT Id, XD__c FROM V35IaX__c',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('obj_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE]; o.add('sum_syss='+rows(r)); }catch(Exception e){ o.add('sum_syss='+obs(e)); }
   try{ o.add('sum_sysq='+rows(Database.query('SELECT SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE'))); }catch(Exception e){ o.add('sum_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids]; o.add('sum_nones='+rows(r)); }catch(Exception e){ o.add('sum_nones='+obs(e)); }
   try{ o.add('sum_noneq='+rows(Database.query('SELECT SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids'))); }catch(Exception e){ o.add('sum_noneq='+obs(e)); }
   try{ o.add('sum_seq='+rows(Database.query('SELECT SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('sum_seq='+obs(e)); }
   try{ o.add('sum_sysa='+rows(Database.query('SELECT SUM(DNum__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('sum_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE]; o.add('max_syss='+rows(r)); }catch(Exception e){ o.add('max_syss='+obs(e)); }
   try{ o.add('max_sysq='+rows(Database.query('SELECT MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE'))); }catch(Exception e){ o.add('max_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids]; o.add('max_nones='+rows(r)); }catch(Exception e){ o.add('max_nones='+obs(e)); }
   try{ o.add('max_noneq='+rows(Database.query('SELECT MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids'))); }catch(Exception e){ o.add('max_noneq='+obs(e)); }
   try{ o.add('max_seq='+rows(Database.query('SELECT MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('max_seq='+obs(e)); }
   try{ o.add('max_sysa='+rows(Database.query('SELECT MAX(DNum__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('max_sysa='+obs(e)); }
   try{ List<SObject> r=[SELECT SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE]; o.add('oks_syss='+rows(r)); }catch(Exception e){ o.add('oks_syss='+obs(e)); }
   try{ o.add('oks_sysq='+rows(Database.query('SELECT SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH SYSTEM_MODE'))); }catch(Exception e){ o.add('oks_sysq='+obs(e)); }
   try{ List<SObject> r=[SELECT SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids]; o.add('oks_nones='+rows(r)); }catch(Exception e){ o.add('oks_nones='+obs(e)); }
   try{ o.add('oks_noneq='+rows(Database.query('SELECT SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids'))); }catch(Exception e){ o.add('oks_noneq='+obs(e)); }
   try{ o.add('oks_seq='+rows(Database.query('SELECT SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids WITH SECURITY_ENFORCED'))); }catch(Exception e){ o.add('oks_seq='+obs(e)); }
   try{ o.add('oks_sysa='+rows(Database.query('SELECT SUM(OkNum__c) total FROM V35Ia__c WHERE Id IN :ids',AccessLevel.SYSTEM_MODE))); }catch(Exception e){ o.add('oks_sysa='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m03(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ o.add('cnt_sysq=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WHERE D1__c = \'d1\' WITH SYSTEM_MODE')); }catch(Exception e){ o.add('cnt_sysq='+obs(e)); }
   try{ Integer r=[SELECT COUNT() FROM V35Ia__c WHERE D1__c = 'd1' WITH SYSTEM_MODE]; o.add('cnt_syss=ok '+r); }catch(Exception e){ o.add('cnt_syss='+obs(e)); }
   try{ o.add('cnt_noneq=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WHERE D1__c = \'d1\'')); }catch(Exception e){ o.add('cnt_noneq='+obs(e)); }
   try{ Integer r=[SELECT COUNT() FROM V35Ia__c WHERE D1__c = 'd1']; o.add('cnt_nones=ok '+r); }catch(Exception e){ o.add('cnt_nones='+obs(e)); }
   try{ o.add('cnt_seq=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WHERE D1__c = \'d1\' WITH SECURITY_ENFORCED')); }catch(Exception e){ o.add('cnt_seq='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
}
