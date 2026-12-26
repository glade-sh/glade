trigger L2SvCGRun on L2SvCG__c (before update, after update) {
    L2Sv.parent('G', Trigger.isBefore, Trigger.old, Trigger.new);
}
