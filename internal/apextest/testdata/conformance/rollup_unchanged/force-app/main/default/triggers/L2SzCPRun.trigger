trigger L2SzCPRun on L2SzCP__c (before update, after update) {
    L2Sz.parent('P', Trigger.isBefore, Trigger.old, Trigger.new);
}
