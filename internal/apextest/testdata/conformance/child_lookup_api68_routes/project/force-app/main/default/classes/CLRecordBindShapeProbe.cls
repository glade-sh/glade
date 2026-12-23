// C3 record bind inside runAs with other query shapes: child ORDER BY, child first, extra parent field, relationship without __r, scalar consumer. Merge base: relationship diagnostic, or rows for the relationship without __r.
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CLRecordBindShapeProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void childOrderByName(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r ORDER BY Name) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
 @IsTest static void childFirst(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT (SELECT Id,Name FROM Kids__r),Id FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
 @IsTest static void parentNameField(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,Name,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
 @IsTest static void relationshipNoSuffix(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
 @IsTest static void scalarConsumer(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ SObject one=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+1; }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
}
