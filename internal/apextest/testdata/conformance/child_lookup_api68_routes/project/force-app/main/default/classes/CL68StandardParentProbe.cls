// C2 inline SOQL at API 68 inside runAs with a standard parent: custom CLAcctChild__c.Account__c lookup to Account. Merge base: rows.
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CL68StandardParentProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void accountParent(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';
  Account a=new Account(Name='a',OwnerId=r.Id);insert a;insert as system new CLAcctChild__c(Name='k',Account__c=a.Id);Id aid=a.Id;
  System.runAs(r){ try{ List<Account> rows=[SELECT Id,(SELECT Id,Name FROM AcctKids__r) FROM Account WHERE Id=:aid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'AcctKids__r\' | {}',o);
 }
}
