@IsTest(SeeAllData=false)
private without sharing class Ag7Path {

 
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
  V35IaP__c p=new V35IaP__c(Name='p1',POk__c='a',PD1__c='b',PD2__c='c',PNum__c=3,PNumOk__c=4,PDate__c=Date.today(),PDateOk__c=Date.today(),PPick__c='one',PPickOk__c='one',PCur__c=5,PCurOk__c=6);insert as system p;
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
   try{ o.add('f_num_u='+rows(Database.query('SELECT FORMAT(Parent__r.PNum__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_num_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m01(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_numok_u='+rows(Database.query('SELECT FORMAT(Parent__r.PNumOk__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_numok_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m02(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_date_u='+rows(Database.query('SELECT FORMAT(Parent__r.PDate__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_date_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m03(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_cur_u='+rows(Database.query('SELECT FORMAT(Parent__r.PCur__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_cur_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m04(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_dl_u='+rows(Database.query('SELECT FORMAT(DParent__r.PNumOk__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_dl_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m05(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_x_u='+rows(Database.query('SELECT FORMAT(XRef__r.CreatedDate) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_x_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m06(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_id_u='+rows(Database.query('SELECT Id, FORMAT(Parent__r.PNum__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_id_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m07(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_noal_u='+rows(Database.query('SELECT FORMAT(Parent__r.PNum__c) FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_noal_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m08(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_own_u='+rows(Database.query('SELECT FORMAT(DNum__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_own_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m09(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_max_u='+rows(Database.query('SELECT FORMAT(MAX(Parent__r.PNum__c)) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_max_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m10(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_maxok_u='+rows(Database.query('SELECT FORMAT(MAX(Parent__r.PNumOk__c)) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_maxok_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m11(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('f_maxown_u='+rows(Database.query('SELECT FORMAT(MAX(DNum__c)) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('f_maxown_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m12(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('c_cur_u='+rows(Database.query('SELECT convertCurrency(Parent__r.PCur__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('c_cur_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m13(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('c_curok_u='+rows(Database.query('SELECT convertCurrency(Parent__r.PCurOk__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('c_curok_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m14(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('c_dl_u='+rows(Database.query('SELECT convertCurrency(DParent__r.PCurOk__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('c_dl_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m15(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('c_max_u='+rows(Database.query('SELECT MAX(convertCurrency(Parent__r.PCur__c)) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('c_max_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m16(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('l_pick_u='+rows(Database.query('SELECT toLabel(Parent__r.PPick__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('l_pick_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m17(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('l_pickok_u='+rows(Database.query('SELECT toLabel(Parent__r.PPickOk__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('l_pickok_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m18(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('l_dl_u='+rows(Database.query('SELECT toLabel(DParent__r.PPickOk__c) f FROM V35Ia__c WITH USER_MODE'))); }catch(Exception e){ o.add('l_dl_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m19(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('d_year_u='+rows(Database.query('SELECT CALENDAR_YEAR(Parent__r.PDate__c) y, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY CALENDAR_YEAR(Parent__r.PDate__c)'))); }catch(Exception e){ o.add('d_year_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m20(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('d_yearok_u='+rows(Database.query('SELECT CALENDAR_YEAR(Parent__r.PDateOk__c) y, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY CALENDAR_YEAR(Parent__r.PDateOk__c)'))); }catch(Exception e){ o.add('d_yearok_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m21(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('d_yeardl_u='+rows(Database.query('SELECT CALENDAR_YEAR(DParent__r.PDateOk__c) y, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY CALENDAR_YEAR(DParent__r.PDateOk__c)'))); }catch(Exception e){ o.add('d_yeardl_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m22(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('d_grponly_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY CALENDAR_YEAR(Parent__r.PDate__c)'))); }catch(Exception e){ o.add('d_grponly_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m23(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('d_where_u='+rows(Database.query('SELECT Id FROM V35Ia__c WHERE CALENDAR_YEAR(Parent__r.PDate__c) = 2026 WITH USER_MODE'))); }catch(Exception e){ o.add('d_where_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m24(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_dl_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY DParent__r.POk__c'))); }catch(Exception e){ o.add('g_dl_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m25(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_dlid_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY DParent__c'))); }catch(Exception e){ o.add('g_dlid_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m26(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_own_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY V35Ia__c.D1__c'))); }catch(Exception e){ o.add('g_own_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m27(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_ownplain_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY D1__c'))); }catch(Exception e){ o.add('g_ownplain_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m28(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_par_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Parent__r.PD1__c'))); }catch(Exception e){ o.add('g_par_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m29(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_parok_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Parent__r.POk__c'))); }catch(Exception e){ o.add('g_parok_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m30(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_seldl_u='+rows(Database.query('SELECT DParent__r.POk__c, COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY DParent__r.POk__c'))); }catch(Exception e){ o.add('g_seldl_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m31(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_x_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY XRef__r.XOk__c'))); }catch(Exception e){ o.add('g_x_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m32(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_two_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY Parent__r.PD1__c, D1__c'))); }catch(Exception e){ o.add('g_two_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m33(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_roll_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY ROLLUP(DParent__r.POk__c)'))); }catch(Exception e){ o.add('g_roll_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m34(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_both_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY DParent__r.PD1__c'))); }catch(Exception e){ o.add('g_both_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m35(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('g_ownobj_u='+rows(Database.query('SELECT COUNT(Id) c FROM V35Ia__c WITH USER_MODE GROUP BY V35Ia__c.DParent__c'))); }catch(Exception e){ o.add('g_ownobj_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m36(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('t_parrev_u='+rows(Database.query('SELECT Id, TYPEOF What WHEN Account THEN Parent.AnnualRevenue END FROM Task WITH USER_MODE'))); }catch(Exception e){ o.add('t_parrev_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m37(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('t_parname_u='+rows(Database.query('SELECT Id, TYPEOF What WHEN Account THEN Parent.Name END FROM Task WITH USER_MODE'))); }catch(Exception e){ o.add('t_parname_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m38(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('t_rev_u='+rows(Database.query('SELECT Id, TYPEOF What WHEN Account THEN AnnualRevenue END FROM Task WITH USER_MODE'))); }catch(Exception e){ o.add('t_rev_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m39(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('t_elsedeep_u='+rows(Database.query('SELECT TYPEOF What WHEN Account THEN AccountNumber ELSE Id END, Account.AnnualRevenue FROM Task WITH USER_MODE'))); }catch(Exception e){ o.add('t_elsedeep_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
 @IsTest static void m40(){
  List<String> o=new List<String>();
  Id rid=ia();Set<Id> ids=new Set<Id>{rid};Map<String,Object> b=new Map<String,Object>{'ids'=>ids};
  System.runAs(reader()){
   try{ o.add('t_ok_u='+rows(Database.query('SELECT Id, TYPEOF What WHEN Account THEN AccountNumber END FROM Task WITH USER_MODE'))); }catch(Exception e){ o.add('t_ok_u='+obs(e)); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }
}
