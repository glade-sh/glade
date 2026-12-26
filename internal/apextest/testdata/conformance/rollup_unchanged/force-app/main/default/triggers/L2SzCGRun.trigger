trigger L2SzCGRun on L2SzCG__c (before update, after update) {
    L2Sz.parent('G', Trigger.isBefore, Trigger.old, Trigger.new);
}
