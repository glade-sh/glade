// C2 inline SOQL shape at API 68 inside runAs: child WHERE, child LIMIT, child ORDER BY, extra parent field. Merge base: rows.
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CL68InlineShapeProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 @IsTest static void childWhere(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r WHERE Name!=null) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void childLimit(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r LIMIT 1) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void childOrderByName(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r ORDER BY Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void parentNameField(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ List<CLParent__c> rows=[SELECT Id,Name,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void inlineControl(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
}
