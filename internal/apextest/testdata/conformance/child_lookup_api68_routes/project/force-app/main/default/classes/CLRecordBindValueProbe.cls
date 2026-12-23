// C3 bound value inside runAs: the record held in an SObject variable, and an unsaved record with no Id. Merge base: relationship diagnostic.
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CLRecordBindValueProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void sobjectVariable(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';
  SObject srec=p;
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:srec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
 @IsTest static void unsavedRecord(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';
  CLParent__c nrec=new CLParent__c(Name='n');
  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:nrec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
}
