// C2 inline SOQL row count at API 68 inside runAs: 0 rows (null bind), 2 rows (no WHERE). Merge base: rows 0 / rows 2.
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CL68InlineRowCountProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void zeroRows(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';
  Id none=null;
  System.runAs(r){ try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:none WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void twoRows(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';
  CLProbeUtil.seed(r,0);
  System.runAs(r){ try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
}
