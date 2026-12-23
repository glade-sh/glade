// C3 record bind inside runAs when the child lookup is readable (CLLookupReader), and runAs the current user. Merge base: rows (readable), relationship diagnostic (current user).
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CLRecordBindAccessProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void readableLookup(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';
  r=CLProbeUtil.lookupReader();p=CLProbeUtil.seed(r,1);pid=p.Id;rec=p;
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
 @IsTest static void runAsCurrentUser(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';
  User me=new User(Id=UserInfo.getUserId());
  System.runAs(me){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
}
