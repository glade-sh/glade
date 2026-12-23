// Child GROUP BY and child FOR UPDATE in a dynamic USER_MODE query inside runAs, at APIs with no row yet.
// reader(): lookup CLChild__c.Parent__c unreadable; lookupReader(): lookup readable.
// Each method asserts the value glade HEAD returns (the clause error), so Passed means Salesforce agrees with HEAD.
@IsTest
private without sharing class CL6ClauseApiProbe {
 @TestSetup static void setup(){CLProbeUtil.makeUsers();}
 static final String QG='SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE';
 static final String QU='SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid WITH USER_MODE';
 static final String QG_NOMODE='SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid';
 static final String QU_NOMODE='SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid';
 static String fmtR(Exception e){ Map<String,Set<String>> m=(e instanceof QueryException)?((QueryException)e).getInaccessibleFields():null; return e.getTypeName()+': '+e.getMessage().substringBefore(' in generated SOQL').substringBefore(' in FROM')+' | '+String.valueOf(m); }
 static String run(User r, String q, Boolean byLevel){
  CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;String o='NO EXCEPTION';
  System.runAs(r){ try{ List<SObject> rows; if(byLevel){ rows=Database.query(q, AccessLevel.USER_MODE); } else { rows=Database.query(q); } o='rows '+rows.size(); }catch(Exception e){o=fmtR(e);} }
  return o;
 }
 @IsTest static void gDirect(){ String o=run(CLProbeUtil.reader(),QG,false);
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o); }
 @IsTest static void uDirect(){ String o=run(CLProbeUtil.reader(),QU,false);
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o); }
 @IsTest static void gAccessLevel(){ String o=run(CLProbeUtil.reader(),QG_NOMODE,true);
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o); }
 @IsTest static void uAccessLevel(){ String o=run(CLProbeUtil.reader(),QU_NOMODE,true);
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o); }
 @IsTest static void gReadableLookup(){ String o=run(CLProbeUtil.lookupReader(),QG,false);
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o); }
 @IsTest static void uReadableLookup(){ String o=run(CLProbeUtil.lookupReader(),QU,false);
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o); }
 @IsTest static void gReadableAccessLevel(){ String o=run(CLProbeUtil.lookupReader(),QG_NOMODE,true);
  CLProbeUtil.check('System.QueryException: only root queries support aggregate expressions | {}',o); }
 @IsTest static void uReadableAccessLevel(){ String o=run(CLProbeUtil.lookupReader(),QU_NOMODE,true);
  CLProbeUtil.check('System.QueryException: unexpected token: \'FOR\' | {}',o); }
}
