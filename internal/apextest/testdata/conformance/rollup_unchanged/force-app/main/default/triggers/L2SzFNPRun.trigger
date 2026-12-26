trigger L2SzFNPRun on L2SzFNP__c (before update, after update) {
    L2Sz.parent('P', Trigger.isBefore, Trigger.old, Trigger.new);
}
