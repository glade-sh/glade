// Child GROUP BY and child FOR UPDATE in a dynamic query, reader inside runAs, lookup CLChild__c.Parent__c unreadable
// unless noted (the ReadableLookup methods run as a reader who can read the lookup). Each method asserts the HEAD value at 68.0, so Passed at 68.0 means Salesforce agrees with HEAD.
// At 61.0 and 67.0 a Fail records the native value (HEAD keeps merge base there).
@IsTest
private without sharing class CL5ClauseOverloadProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 static String fmtR(Exception e){ Map<String,Set<String>> m=(e instanceof QueryException)?((QueryException)e).getInaccessibleFields():null; return e.getTypeName()+': '+e.getMessage().substringBefore(' in generated SOQL').substringBefore(' in FROM')+' | '+String.valueOf(m); }
 static final String QG='SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE';
 static final String QU='SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid WITH USER_MODE';
 static final String QG_NOMODE='SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid';
 static final String QU_NOMODE='SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid';
 static final String QG_NAME='SELECT Id,(SELECT Name FROM Kids__r GROUP BY Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE';
 @IsTest static void gDirect(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QG); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void uDirect(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QU); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o);
 }
 @IsTest static void gAccessLevel(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QG_NOMODE, AccessLevel.USER_MODE); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void uAccessLevel(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QU_NOMODE, AccessLevel.USER_MODE); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o);
 }
 @IsTest static void gGroupByNameOnly(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QG_NAME); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void gReadableLookup(){
  User r=CLProbeUtil.lookupReader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QG); o='rows '+rows.size(); }catch(Exception e){o=fmtR(e);} }
  CLProbeUtil.check('System.QueryException: soql: aggregate child relationship subqueries are not supported | {}',o);
 }
 @IsTest static void uReadableLookup(){
  User r=CLProbeUtil.lookupReader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QU); o='rows '+rows.size(); }catch(Exception e){o=fmtR(e);} }
  CLProbeUtil.check('rows 1',o);
 }
}
