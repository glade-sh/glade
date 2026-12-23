// Child GROUP BY and child FOR UPDATE in a one-argument Database.query, reader inside runAs, lookup CLChild__c.Parent__c unreadable.
// Each method asserts the HEAD value at 68.0 (the native value of the direct call there).
// At 50.0 and 61.0 HEAD returns "System.QueryException: Didn't understand relationship 'Kids__r' | {}" (merge base), so a Fail records the native value.
@IsTest
private without sharing class CL4ClauseRouteProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 static final String QG='SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE';
 static final String QU='SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid WITH USER_MODE';
 static String helper(String q, Id pid){ String o; try{ List<SObject> rows=Database.query(q); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
 with sharing class Shared { String run(String q, Id pid){ String o; try{ List<SObject> rows=Database.query(q); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; } }
 @IsTest static void gDirect(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QG); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void gSameClassHelper(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ o=helper(QG,pid); }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void gUtilityClass(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ o=CL4ClauseUtil.run(QG,pid); }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void gWithSharingInner(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ o=new Shared().run(QG,pid); }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void gNestedRunAs(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ System.runAs(r){ try{ List<SObject> rows=Database.query(QG); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} } }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void gTwoRows(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,2);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QG); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void gTriggerOrigin(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);String o='NO EXCEPTION';
  System.runAs(r){ CLProbeUtil.signalParent=p.Id;CLProbeUtil.signalKind='groupby'; insert new CLSignal__c(Name='s'); o=CLProbeUtil.signalObs; }
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o);
 }
 @IsTest static void uDirect(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QU); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o);
 }
 @IsTest static void uSameClassHelper(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ o=helper(QU,pid); }
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o);
 }
 @IsTest static void uUtilityClass(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ o=CL4ClauseUtil.run(QU,pid); }
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o);
 }
 @IsTest static void uWithSharingInner(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ o=new Shared().run(QU,pid); }
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o);
 }
 @IsTest static void uNestedRunAs(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ System.runAs(r){ try{ List<SObject> rows=Database.query(QU); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} } }
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o);
 }
 @IsTest static void uTwoRows(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,2);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows=Database.query(QU); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o);
 }
 @IsTest static void uTriggerOrigin(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);String o='NO EXCEPTION';
  System.runAs(r){ CLProbeUtil.signalParent=p.Id;CLProbeUtil.signalKind='forupdate'; insert new CLSignal__c(Name='s'); o=CLProbeUtil.signalObs; }
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o);
 }
}
