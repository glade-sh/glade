trigger L2SzXGRun on L2SzXG__c (before update, after update) {
    L2Sz.parent('G', Trigger.isBefore, Trigger.old, Trigger.new);
}
