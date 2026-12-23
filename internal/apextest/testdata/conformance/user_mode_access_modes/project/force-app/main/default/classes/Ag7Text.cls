@IsTest(SeeAllData=false)
private without sharing class Ag7Text {

 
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
   try{ o.add('f5_mixed='+rows(Database.query('SELECT Id, Ok1__c, D1__c, D2__c, D3__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('f5_mixed='+obs(e)); }
   try{ o.add('f5_alldenied='+rows(Database.query('SELECT D1__c, D2__c, D3__c, D4__c, D5__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('f5_alldenied='+obs(e)); }
   try{ o.add('f6_types='+rows(Database.query('SELECT Id, Ok1__c, D1__c, DNum__c, DDate__c, Ok2__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('f6_types='+obs(e)); }
   try{ o.add('f5_eq='+rows(Database.query('SELECT Id, Ok1__c, D1__c, D2__c, D3__c FROM V35Ia__c WHERE Id = :rid WITH USER_MODE'))); }catch(Exception e){ o.add('f5_eq='+obs(e)); }
   try{ o.add('f5_orderdenied='+rows(Database.query('SELECT Id, Ok1__c, D1__c, Ok2__c, Ok3__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ORDER BY D2__c'))); }catch(Exception e){ o.add('f5_orderdenied='+obs(e)); }
   try{ o.add('f4_orderdesc='+rows(Database.query('SELECT Id, Ok1__c, D1__c, D2__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ORDER BY Ok1__c DESC'))); }catch(Exception e){ o.add('f4_orderdesc='+obs(e)); }
   try{ o.add('f4_order2='+rows(Database.query('SELECT Id, Ok1__c, D1__c, D2__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ORDER BY Ok1__c, Ok2__c DESC'))); }catch(Exception e){ o.add('f4_order2='+obs(e)); }
   try{ o.add('f3_orderselected='+rows(Database.query('SELECT Id, Ok1__c, D1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ORDER BY D1__c'))); }catch(Exception e){ o.add('f3_orderselected='+obs(e)); }
   try{ o.add('f2_orderdenied_unselected='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ORDER BY D1__c'))); }catch(Exception e){ o.add('f2_orderdenied_unselected='+obs(e)); }
   try{ o.add('f3_limit='+rows(Database.query('SELECT Id, D1__c, D2__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE LIMIT 5'))); }catch(Exception e){ o.add('f3_limit='+obs(e)); }
   try{ o.add('f3_limit_offset='+rows(Database.query('SELECT Id, D1__c, D2__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE LIMIT 5 OFFSET 0'))); }catch(Exception e){ o.add('f3_limit_offset='+obs(e)); }
   try{ o.add('f2_where_denied='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE D1__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('f2_where_denied='+obs(e)); }
   try{ o.add('f3_where_ok_denied_and='+rows(Database.query('SELECT Id, Ok1__c, D1__c FROM V35Ia__c WHERE Ok1__c = \'x\' AND D2__c = \'y\' WITH USER_MODE'))); }catch(Exception e){ o.add('f3_where_ok_denied_and='+obs(e)); }
   try{ o.add('f3_where_or='+rows(Database.query('SELECT Id, Ok1__c, D1__c FROM V35Ia__c WHERE Id = :rid OR D2__c = \'y\' WITH USER_MODE'))); }catch(Exception e){ o.add('f3_where_or='+obs(e)); }
   try{ o.add('f3_where_nonid='+rows(Database.query('SELECT Id, D1__c, D2__c FROM V35Ia__c WHERE Ok1__c = \'a\' WITH USER_MODE'))); }catch(Exception e){ o.add('f3_where_nonid='+obs(e)); }
   try{ o.add('f3_nowhere='+rows(Database.query('SELECT Id, D1__c, D2__c FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f3_nowhere='+obs(e)); }
   try{ o.add('f1_nonid_where='+rows(Database.query('SELECT D1__c FROM V35Ia__c WHERE Ok1__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('f1_nonid_where='+obs(e)); }
   try{ o.add('f4_eq_3denied='+rows(Database.query('SELECT Id, D1__c, D2__c, D3__c FROM V35Ia__c WHERE Id = :rid WITH USER_MODE'))); }catch(Exception e){ o.add('f4_eq_3denied='+obs(e)); }
   try{ o.add('f2_where_self='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE D1__c != null WITH USER_MODE'))); }catch(Exception e){ o.add('f2_where_self='+obs(e)); }
   try{ o.add('f2_where_inlist='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE D1__c IN (\'a\', \'b\') WITH USER_MODE'))); }catch(Exception e){ o.add('f2_where_inlist='+obs(e)); }
   try{ o.add('f3_where_number='+rows(Database.query('SELECT Id, Ok1__c, DNum__c FROM V35Ia__c WHERE DNum__c > 5 WITH USER_MODE'))); }catch(Exception e){ o.add('f3_where_number='+obs(e)); }
   try{ o.add('f3_case='+rows(Database.query('SELECT id, d1__c, D2__C FROM v35ia__c WHERE id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('f3_case='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m01(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ o.add('f3_format='+rows(Database.query('SELECT Id, FORMAT(DNum__c) f, D1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('f3_format='+obs(e)); }
   try{ o.add('rel_parent_denied='+rows(Database.query('SELECT Id, Parent__r.POk__c, Parent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('rel_parent_denied='+obs(e)); }
   try{ o.add('rel_parent_own_denied='+rows(Database.query('SELECT Id, D1__c, Parent__r.PD1__c, Parent__r.PD2__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('rel_parent_own_denied='+obs(e)); }
   try{ o.add('rel_parent_ok='+rows(Database.query('SELECT Id, Parent__r.POk__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('rel_parent_ok='+obs(e)); }
   try{ o.add('rel_deniedlookup='+rows(Database.query('SELECT Id, DParent__c, DParent__r.POk__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('rel_deniedlookup='+obs(e)); }
   try{ o.add('rel_deniedlookup_name='+rows(Database.query('SELECT Id, DParent__r.Name FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('rel_deniedlookup_name='+obs(e)); }
   try{ o.add('rel_where='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE Parent__r.PD1__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('rel_where='+obs(e)); }
   try{ o.add('rel_order='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ORDER BY Parent__r.PD1__c'))); }catch(Exception e){ o.add('rel_order='+obs(e)); }
   try{ o.add('rel_object_denied='+rows(Database.query('SELECT Id, XRef__r.Name, XRef__r.XD__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('rel_object_denied='+obs(e)); }
   try{ o.add('rel_object_denied_ok='+rows(Database.query('SELECT Id, XRef__r.XOk__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('rel_object_denied_ok='+obs(e)); }
   try{ o.add('rel_semijoin='+rows(Database.query('SELECT Id, D2__c FROM V35Ia__c WHERE Parent__c IN (SELECT Id FROM V35IaP__c WHERE PD1__c = \'x\') WITH USER_MODE'))); }catch(Exception e){ o.add('rel_semijoin='+obs(e)); }
   try{ o.add('sub_child='+rows(Database.query('SELECT Id, (SELECT Id, CD1__c FROM Kids__r) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('sub_child='+obs(e)); }
   try{ o.add('sub_child_both='+rows(Database.query('SELECT Id, D1__c, (SELECT COk__c, CD1__c, CD2__c FROM Kids__r) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('sub_child_both='+obs(e)); }
   try{ o.add('sub_child_where='+rows(Database.query('SELECT Id, (SELECT Id FROM Kids__r WHERE CD1__c = \'x\') FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('sub_child_where='+obs(e)); }
   try{ o.add('agg_count_field='+rows(Database.query('SELECT COUNT(D1__c) c FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('agg_count_field='+obs(e)); }
   try{ o.add('agg_max='+rows(Database.query('SELECT MAX(DNum__c) m FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('agg_max='+obs(e)); }
   try{ o.add('agg_group='+rows(Database.query('SELECT D1__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY D1__c'))); }catch(Exception e){ o.add('agg_group='+obs(e)); }
   try{ o.add('agg_group2='+rows(Database.query('SELECT D1__c, D2__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY D1__c, D2__c'))); }catch(Exception e){ o.add('agg_group2='+obs(e)); }
   try{ o.add('agg_group_ok_sum_denied='+rows(Database.query('SELECT Ok1__c, SUM(DNum__c) s FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('agg_group_ok_sum_denied='+obs(e)); }
   try{ o.add('agg_having='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c HAVING SUM(DNum__c) > 1'))); }catch(Exception e){ o.add('agg_having='+obs(e)); }
   try{ o.add('count_where_denied=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WHERE D1__c = \'x\' WITH USER_MODE')); }catch(Exception e){ o.add('count_where_denied='+obs(e)); }
   try{ o.add('count_ok=ok '+Database.countQuery('SELECT COUNT() FROM V35Ia__c WHERE Ok1__c = \'x\' WITH USER_MODE')); }catch(Exception e){ o.add('count_ok='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m02(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ o.add('lock_for_update='+rows(Database.query('SELECT Id, D1__c, D2__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE FOR UPDATE'))); }catch(Exception e){ o.add('lock_for_update='+obs(e)); }
   try{ o.add('allrows='+rows(Database.query('SELECT Id, D1__c, D2__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ALL ROWS'))); }catch(Exception e){ o.add('allrows='+obs(e)); }
   try{ o.add('x_object_denied5='+rows(Database.query('SELECT Id, Name, XOk__c, XD__c, CreatedDate FROM V35IaX__c WITH USER_MODE'))); }catch(Exception e){ o.add('x_object_denied5='+obs(e)); }
   try{ o.add('x_object_denied1='+rows(Database.query('SELECT Id FROM V35IaX__c WITH USER_MODE'))); }catch(Exception e){ o.add('x_object_denied1='+obs(e)); }
   try{ o.add('acct_f6='+rows(Database.query('SELECT Id, Name, AccountNumber, AnnualRevenue, Description, Phone FROM Account WHERE Id IN :aids WITH USER_MODE'))); }catch(Exception e){ o.add('acct_f6='+obs(e)); }
   try{ o.add('acct_f4='+rows(Database.query('SELECT Id, AccountNumber, AnnualRevenue, Phone FROM Account WHERE Id IN :aids WITH USER_MODE'))); }catch(Exception e){ o.add('acct_f4='+obs(e)); }
   try{ o.add('acct_rel='+rows(Database.query('SELECT Id, Parent.AnnualRevenue, Parent.Description FROM Account WHERE Id IN :aids WITH USER_MODE'))); }catch(Exception e){ o.add('acct_rel='+obs(e)); }
   try{ o.add('acct_rel2='+rows(Database.query('SELECT Id, Parent.Parent.AnnualRevenue FROM Account WHERE Id IN :aids WITH USER_MODE'))); }catch(Exception e){ o.add('acct_rel2='+obs(e)); }
   try{ o.add('acct_rel_name='+rows(Database.query('SELECT Id, Name, Parent.Name, Parent.Phone FROM Account WHERE Id IN :aids WITH USER_MODE'))); }catch(Exception e){ o.add('acct_rel_name='+obs(e)); }
   try{ o.add('acct_where='+rows(Database.query('SELECT Id, AccountNumber FROM Account WHERE AnnualRevenue > 5 WITH USER_MODE'))); }catch(Exception e){ o.add('acct_where='+obs(e)); }
   try{ o.add('acct_ok='+rows(Database.query('SELECT Id, AccountNumber, Industry FROM Account WHERE Id IN :aids WITH USER_MODE'))); }catch(Exception e){ o.add('acct_ok='+obs(e)); }
   try{ o.add('opp_f7='+rows(Database.query('SELECT Id, Name, StageName, CloseDate, Amount, NextStep, LeadSource FROM Opportunity WHERE Id IN :oids WITH USER_MODE'))); }catch(Exception e){ o.add('opp_f7='+obs(e)); }
   try{ o.add('opp_rel='+rows(Database.query('SELECT Id, Name, Amount, Account.AnnualRevenue, Account.Name FROM Opportunity WHERE Id IN :oids WITH USER_MODE'))); }catch(Exception e){ o.add('opp_rel='+obs(e)); }
   try{ o.add('opp_rel_deep='+rows(Database.query('SELECT Id, Account.Parent.AnnualRevenue FROM Opportunity WHERE Id IN :oids WITH USER_MODE'))); }catch(Exception e){ o.add('opp_rel_deep='+obs(e)); }
   try{ o.add('opp_where='+rows(Database.query('SELECT Id, StageName FROM Opportunity WHERE Amount > 5 WITH USER_MODE'))); }catch(Exception e){ o.add('opp_where='+obs(e)); }
   try{ o.add('opp_f4='+rows(Database.query('SELECT Id, StageName, Amount, Description FROM Opportunity WHERE Id IN :oids WITH USER_MODE ORDER BY StageName'))); }catch(Exception e){ o.add('opp_f4='+obs(e)); }
   try{ o.add('typeof_when='+rows(Database.query('SELECT Id, TYPEOF What WHEN Account THEN Id, AnnualRevenue, Description ELSE Id END FROM Task WHERE Id = :tid WITH USER_MODE'))); }catch(Exception e){ o.add('typeof_when='+obs(e)); }
   try{ o.add('typeof_when_ok='+rows(Database.query('SELECT Id, TYPEOF What WHEN Account THEN Id, AccountNumber ELSE Id END FROM Task WHERE Id = :tid WITH USER_MODE'))); }catch(Exception e){ o.add('typeof_when_ok='+obs(e)); }
   try{ o.add('task_f4='+rows(Database.query('SELECT Id, Subject, Description, ActivityDate FROM Task WHERE Id = :tid WITH USER_MODE'))); }catch(Exception e){ o.add('task_f4='+obs(e)); }
   try{ o.add('m_where_then_order='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE D2__c = \'x\' WITH USER_MODE ORDER BY D1__c'))); }catch(Exception e){ o.add('m_where_then_order='+obs(e)); }
   try{ o.add('m_order_select='+rows(Database.query('SELECT Id, D3__c, D1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ORDER BY D2__c'))); }catch(Exception e){ o.add('m_order_select='+obs(e)); }
   try{ o.add('m_rel_before_own='+rows(Database.query('SELECT Id, Parent__r.PD1__c, D1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('m_rel_before_own='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m03(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ o.add('m_sub_before_own='+rows(Database.query('SELECT Id, (SELECT Id, CD1__c FROM Kids__r), D1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('m_sub_before_own='+obs(e)); }
   try{ o.add('m_rel_order_select='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ORDER BY Parent__r.PD1__c'))); }catch(Exception e){ o.add('m_rel_order_select='+obs(e)); }
   try{ o.add('m_rel_where_own_where='+rows(Database.query('SELECT Id, Ok1__c FROM V35Ia__c WHERE Parent__r.PD1__c = \'x\' AND D1__c = \'y\' WITH USER_MODE'))); }catch(Exception e){ o.add('m_rel_where_own_where='+obs(e)); }
   try{ o.add('m_dup_where_select='+rows(Database.query('SELECT Id, D1__c FROM V35Ia__c WHERE D1__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('m_dup_where_select='+obs(e)); }
   try{ o.add('m_x_name_only='+rows(Database.query('SELECT Name FROM V35IaX__c WITH USER_MODE'))); }catch(Exception e){ o.add('m_x_name_only='+obs(e)); }
   try{ o.add('m_x_where='+rows(Database.query('SELECT Id FROM V35IaX__c WHERE XD__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('m_x_where='+obs(e)); }
   try{ o.add('m_x_order='+rows(Database.query('SELECT Id, XOk__c FROM V35IaX__c WITH USER_MODE ORDER BY XD__c'))); }catch(Exception e){ o.add('m_x_order='+obs(e)); }
   try{ o.add('m_rel_x_where='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE XRef__r.XD__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('m_rel_x_where='+obs(e)); }
   try{ o.add('m_denied_lookup_where='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE DParent__r.POk__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('m_denied_lookup_where='+obs(e)); }
   try{ o.add('m_denied_lookup_parent_denied='+rows(Database.query('SELECT Id, DParent__r.PD1__c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('m_denied_lookup_parent_denied='+obs(e)); }
   try{ o.add('m_agg_count_where='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WHERE D1__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('m_agg_count_where='+obs(e)); }
   try{ o.add('m_sub_child_order='+rows(Database.query('SELECT Id, (SELECT Id FROM Kids__r ORDER BY CD1__c) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('m_sub_child_order='+obs(e)); }
   try{ o.add('m_sub_child_parent_field='+rows(Database.query('SELECT Id, (SELECT Id, Ia__r.D1__c FROM Kids__r) FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('m_sub_child_parent_field='+obs(e)); }
   try{ o.add('m_antijoin='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Id NOT IN (SELECT Ia__c FROM V35IaC__c WHERE CD1__c = \'x\') WITH USER_MODE'))); }catch(Exception e){ o.add('m_antijoin='+obs(e)); }
   try{ o.add('m_owner_rel='+rows(Database.query('SELECT Id, Owner.Email FROM Account WHERE Id IN :aids WITH USER_MODE'))); }catch(Exception e){ o.add('m_owner_rel='+obs(e)); }
   try{ o.add('m_createdby_rel='+rows(Database.query('SELECT Id, CreatedBy.Email FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('m_createdby_rel='+obs(e)); }
   try{ o.add('m_case_rel='+rows(Database.query('SELECT Id, parent__r.pd1__c FROM v35ia__c WHERE id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('m_case_rel='+obs(e)); }
   try{ o.add('m_child_to_parent_own='+rows(Database.query('SELECT Id, CD1__c, Ia__r.D1__c, Ia__r.Ok1__c FROM V35IaC__c WITH USER_MODE'))); }catch(Exception e){ o.add('m_child_to_parent_own='+obs(e)); }
   try{ o.add('g_group_in='+rows(Database.query('SELECT D1__c, COUNT(Id) c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY D1__c'))); }catch(Exception e){ o.add('g_group_in='+obs(e)); }
   try{ o.add('g_group_in_having='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY Ok1__c HAVING SUM(DNum__c) > 1'))); }catch(Exception e){ o.add('g_group_in_having='+obs(e)); }
   try{ o.add('g_having_count='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c HAVING COUNT(D1__c) > 1'))); }catch(Exception e){ o.add('g_having_count='+obs(e)); }
   try{ o.add('g_where_group='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WHERE D1__c = \'x\' WITH USER_MODE GROUP BY Ok1__c'))); }catch(Exception e){ o.add('g_where_group='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m04(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Id aid=acct();Set<Id> aids=new Set<Id>{aid};Id oid=opp();Set<Id> oids=new Set<Id>{oid};Id tid=task();
  System.runAs(reader()){
   try{ o.add('g_group_only='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY D1__c'))); }catch(Exception e){ o.add('g_group_only='+obs(e)); }
   try{ o.add('g_group_only_in='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY D1__c'))); }catch(Exception e){ o.add('g_group_only_in='+obs(e)); }
   try{ o.add('g_sum_in='+rows(Database.query('SELECT SUM(DNum__c) s FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('g_sum_in='+obs(e)); }
   try{ o.add('g_group_in_having_both='+rows(Database.query('SELECT D1__c, COUNT(Id) c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY D1__c HAVING SUM(DNum__c) > 1'))); }catch(Exception e){ o.add('g_group_in_having_both='+obs(e)); }
   try{ o.add('g_min_two='+rows(Database.query('SELECT MIN(DNum__c) a, MAX(DDate__c) b FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('g_min_two='+obs(e)); }
   try{ o.add('g_group_two_in='+rows(Database.query('SELECT D1__c, D2__c, COUNT(Id) c FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE GROUP BY D1__c, D2__c'))); }catch(Exception e){ o.add('g_group_two_in='+obs(e)); }
   try{ o.add('g_group_order='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Ok1__c ORDER BY COUNT(D1__c)'))); }catch(Exception e){ o.add('g_group_order='+obs(e)); }
   try{ o.add('o_where_group='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WHERE D2__c = \'x\' WITH USER_MODE GROUP BY D1__c'))); }catch(Exception e){ o.add('o_where_group='+obs(e)); }
   try{ o.add('o_where_having='+rows(Database.query('SELECT Ok1__c, COUNT(Id) c FROM V35Ia__c WHERE D2__c = \'x\' WITH USER_MODE GROUP BY Ok1__c HAVING SUM(DNum__c) > 1'))); }catch(Exception e){ o.add('o_where_having='+obs(e)); }
   try{ o.add('o_group_having='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY D1__c HAVING COUNT(D2__c) > 1'))); }catch(Exception e){ o.add('o_group_having='+obs(e)); }
   try{ o.add('o_where_semi_then_own='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE D1__c = \'x\' AND Id IN (SELECT Ia__c FROM V35IaC__c WHERE CD1__c = \'y\') WITH USER_MODE'))); }catch(Exception e){ o.add('o_where_semi_then_own='+obs(e)); }
   try{ o.add('o_semi_then_where_own='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE Id IN (SELECT Ia__c FROM V35IaC__c WHERE CD1__c = \'y\') AND D1__c = \'x\' WITH USER_MODE'))); }catch(Exception e){ o.add('o_semi_then_where_own='+obs(e)); }
   try{ o.add('o_child_select_where='+rows(Database.query('SELECT Id, (SELECT CD1__c FROM Kids__r WHERE CD2__c = \'x\') FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE'))); }catch(Exception e){ o.add('o_child_select_where='+obs(e)); }
   try{ o.add('o_child_where_then_order='+rows(Database.query('SELECT Id, (SELECT Id FROM Kids__r WHERE CD1__c = \'x\') FROM V35Ia__c WHERE Id IN :ids WITH USER_MODE ORDER BY D1__c'))); }catch(Exception e){ o.add('o_child_where_then_order='+obs(e)); }
   try{ o.add('o_datefn='+rows(Database.query('SELECT CALENDAR_YEAR(DDate__c) y, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY CALENDAR_YEAR(DDate__c)'))); }catch(Exception e){ o.add('o_datefn='+obs(e)); }
   try{ o.add('o_count_distinct='+rows(Database.query('SELECT COUNT_DISTINCT(D1__c) c FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('o_count_distinct='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
}
