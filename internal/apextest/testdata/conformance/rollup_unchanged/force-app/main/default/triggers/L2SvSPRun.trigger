trigger L2SvSPRun on L2SvSP__c (before update, after update) {
    L2Sv.parent('P', Trigger.isBefore, Trigger.old, Trigger.new);
}
