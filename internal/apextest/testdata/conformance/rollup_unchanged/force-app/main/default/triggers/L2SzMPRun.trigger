trigger L2SzMPRun on L2SzMP__c (before update, after update) {
    L2Sz.parent('P', Trigger.isBefore, Trigger.old, Trigger.new);
}
