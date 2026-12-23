// Relay helper; its own API version is part of the probe (60.0).
public without sharing class CLRelayHelper60 {
 public static String inline(Id pid){ String o; try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
 public static String record(CLParent__c rec){ String o; try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
 public static String relayInline(Id pid){ return CLRelayHelper68.inline(pid); }
}
