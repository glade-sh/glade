// Utility class at the case API; runs the plain dynamic query.
public without sharing class CL3DynUtil {
 public static String query(Id pid){ String o; try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
 public static String forLoop(Id pid){ String o; try{ Integer n=0; for(CLParent__c x:[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]){n++;} o='rows '+n; }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
 public static String noSuffix(SObject rec){ String o; try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
}
