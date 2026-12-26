trigger L2SvNPRun on L2SvNP__c (before update, after update) {
    L2Sv.parent('P', Trigger.isBefore, Trigger.old, Trigger.new);
}
