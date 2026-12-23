// Inline SOQL for loops at API 68 inside runAs, lookup unreadable, other than the captured single-bind loop (child_lookup_api68_routes/org.tsv:3).
// HEAD: QueryException "Variable does not exist: tmpVar1" with {}. Merge base: the loop runs (rows N).
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CL3ForLoopProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void twoBinds(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String nm='p';String o='NO EXCEPTION';
  System.runAs(r){ try{ Integer n=0;for(CLParent__c x:[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid AND Name=:nm WITH USER_MODE]){n++;} o='rows '+n; }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Variable does not exist: tmpVar1 | {}',o);
 }
 @IsTest static void listBatch(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ Integer n=0;for(List<CLParent__c> b:[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]){n+=b.size();} o='rows '+n; }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Variable does not exist: tmpVar1 | {}',o);
 }
 @IsTest static void childBindOnly(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);String nm='zz';String o='NO EXCEPTION';
  System.runAs(r){ try{ Integer n=0;for(CLParent__c x:[SELECT Id,(SELECT Id,Name FROM Kids__r WHERE Name!=:nm) FROM CLParent__c WITH USER_MODE]){n++;} o='rows '+n; }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Variable does not exist: tmpVar1 | {}',o);
 }
 @IsTest static void nullBind(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=null;String o='NO EXCEPTION';
  System.runAs(r){ try{ Integer n=0;for(CLParent__c x:[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]){n++;} o='rows '+n; }catch(Exception e){o=CLProbeUtil.fmt(e);} }
  CLProbeUtil.check('System.QueryException: Variable does not exist: tmpVar1 | {}',o);
 }
 @IsTest static void utilityClass(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ o=CL3DynUtil.forLoop(pid); }
  CLProbeUtil.check('System.QueryException: Variable does not exist: tmpVar1 | {}',o);
 }
 @IsTest static void triggerOrigin(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);String o='NO EXCEPTION';
  System.runAs(r){ CLProbeUtil.signalParent=p.Id;CLProbeUtil.signalKind='forloop'; insert new CLSignal__c(Name='s'); o=CLProbeUtil.signalObs; }
  CLProbeUtil.check('System.QueryException: Variable does not exist: tmpVar1 | {}',o);
 }
}
