// C2 inline SOQL and C3 record bind at API 68 inside runAs, run from an inner class declared with sharing, inherited sharing, or no keyword. Merge base: rows (C2), relationship diagnostic (C3).
// Each method asserts the HEAD value. Passed = Salesforce agrees with HEAD.
@IsTest
private without sharing class CL68SharingProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 public with sharing class WithS {
  public String inline(Id pid){ String o; try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
  public String record(CLParent__c rec){ String o; try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
 }
 public inherited sharing class InhS {
  public String inline(Id pid){ String o; try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
  public String record(CLParent__c rec){ String o; try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
 }
 public class NoKw {
  public String inline(Id pid){ String o; try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
  public String record(CLParent__c rec){ String o; try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
 }
 @IsTest static void withSharingInline(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=new WithS().inline(pid); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void withSharingRecord(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=new WithS().record(rec); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
 @IsTest static void inheritedSharingInline(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=new InhS().inline(pid); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void inheritedSharingRecord(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=new InhS().record(rec); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
 @IsTest static void noKeywordInline(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=new NoKw().inline(pid); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Didn\'t understand relationship \'Kids__r\' | {}',o);
 }
 @IsTest static void noKeywordRecord(){
  User r=CLProbeUtil.reader();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';

  System.runAs(r){ try{ o=new NoKw().record(rec); }catch(Exception e){o=CLProbeUtil.fmt(e);} }

  CLProbeUtil.check('System.QueryException: Invalid bind expression type of CLParent__c for column of type Id | {}',o);
 }
}
