// Record bind (Id = :rec) with the relationship written without __r, lookup unreadable, inside runAs, on routes other than the captured direct call
// (child_lookup_api68_routes/org.tsv:17-20). HEAD: "Didn't understand relationship 'Kids'" with {}. Merge base: rows 1.
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CL3NoSuffixRecordProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 with sharing class Shared { String run(CLParent__c rec){ String o; try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; } }
 @IsTest static void withSharingInner(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);String o='NO EXCEPTION';
  System.runAs(r){ o=new Shared().run(p); }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids\' | {}',o);
 }
 @IsTest static void utilitySObjectParam(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);String o='NO EXCEPTION';
  System.runAs(r){ o=CL3DynUtil.noSuffix(p); }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids\' | {}',o);
 }
 @IsTest static void nestedRunAs(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);CLParent__c rec=p;String o='NO EXCEPTION';
  System.runAs(r){ System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} } }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids\' | {}',o);
 }
 @IsTest static void triggerOrigin(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);String o='NO EXCEPTION';
  System.runAs(r){ CLProbeUtil.signalParent=p.Id;CLProbeUtil.signalKind='nosuffix'; insert new CLSignal__c(Name='s'); o=CLProbeUtil.signalObs; }
  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids\' | {}',o);
 }
}
