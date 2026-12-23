trigger CLSignalProbeTrigger on CLSignal__c (after insert) {
 if(CLProbeUtil.signalKind==null) return;
 String kind=CLProbeUtil.signalKind; CLProbeUtil.signalKind=null;
 Id pid=CLProbeUtil.signalParent; String o='NO EXCEPTION';
 try{
  if(kind=='groupby'){ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }
  else if(kind=='forupdate'){ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); }
 }catch(Exception e){o=CLProbeUtil.fmt(e);}
 CLProbeUtil.signalObs=o;
}
