trigger L2SvSXPRun on L2SvSXP__c (before update, after update) {
    L2Sv.parent('P', Trigger.isBefore, Trigger.old, Trigger.new);
}
