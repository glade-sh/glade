// Dynamic Database.query shapes at API 68 inside runAs, lookup CLChild__c.Parent__c unreadable. HEAD lists the lookup in getInaccessibleFields(); merge base returns the same message with {}.
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CL3DynamicShapeProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void plainControl(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 @IsTest static void childOrderByName(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r ORDER BY Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 @IsTest static void childFirst(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT (SELECT Id,Name FROM Kids__r),Id FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 @IsTest static void childNameId(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Name,Id FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 @IsTest static void childGroupBy(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 @IsTest static void childForUpdate(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 @IsTest static void childWhere(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r WHERE Name!=null) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 @IsTest static void childLimit(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r LIMIT 5) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 @IsTest static void parentIdNotEqual(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id!=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 static String sameClassHelper(Id pid){ String o; try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
 @IsTest static void viaSameClassHelper(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ o=sameClassHelper(pid); }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
 @IsTest static void viaUtilityClass(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ o=CL3DynUtil.query(pid); }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {CLChild__c={Parent__c}}',o);
 }
}
