trigger CLSignalProbeTrigger on CLSignal__c (after insert) {
 if(CLProbeUtil.signalKind==null) return;
 String kind=CLProbeUtil.signalKind; CLProbeUtil.signalKind=null;
 Id pid=CLProbeUtil.signalParent; CLParent__c rec=new CLParent__c(Id=pid); String o='NO EXCEPTION';
 try{
  if(kind=='forloop'){ Integer n=0; for(CLParent__c x:[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]){n++;} o='rows '+n; }
  else if(kind=='nosuffix'){ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size(); }
 }catch(Exception e){o=CLProbeUtil.fmt(e);}
 CLProbeUtil.signalObs=o;
}
