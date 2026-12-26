trigger L2SzFSPRun on L2SzFSP__c (before update, after update) {
    L2Sz.parent('P', Trigger.isBefore, Trigger.old, Trigger.new);
}
