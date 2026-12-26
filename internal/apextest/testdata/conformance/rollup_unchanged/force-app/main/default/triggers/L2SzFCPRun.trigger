trigger L2SzFCPRun on L2SzFCP__c (before update, after update) {
    L2Sz.parent('P', Trigger.isBefore, Trigger.old, Trigger.new);
}
