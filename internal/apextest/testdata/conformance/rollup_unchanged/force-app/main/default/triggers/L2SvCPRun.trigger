trigger L2SvCPRun on L2SvCP__c (before update, after update) {
    L2Sv.parent('P', Trigger.isBefore, Trigger.old, Trigger.new);
}
