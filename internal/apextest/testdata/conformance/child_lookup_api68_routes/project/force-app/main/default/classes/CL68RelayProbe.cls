// Relay chains inside runAs. The test class runs at the case API; CLRelayHelper68 must stay at 68.0 and CLRelayHelper60 at 60.0. Merge base: rows (inline via 68), relationship diagnostic (record binds).
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CL68RelayProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void inlineViaHelper68(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=CLRelayHelper68.inline(pid); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void inlineVia60Then68(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=CLRelayHelper60.relayInline(pid); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void recordViaHelper68(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=CLRelayHelper68.record(rec); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
 @IsTest static void recordViaHelper60(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=CLRelayHelper60.record(rec); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
}
