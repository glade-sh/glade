// C2 inline SOQL and C3 record bind run by an API 68 after-insert trigger on CLSignal__c, fired by the reader inside runAs. Merge base: rows (C2), relationship diagnostic (C3).
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CL68TriggerOriginProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void triggerInline(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ CLProbeUtil.signalParent=pid;CLProbeUtil.signalKind='inline';insert new CLSignal__c(Name='s'); o=CLProbeUtil.signalObs; }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void triggerRecord(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ CLProbeUtil.signalParent=pid;CLProbeUtil.signalKind='record';insert new CLSignal__c(Name='s'); o=CLProbeUtil.signalObs; }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
}
