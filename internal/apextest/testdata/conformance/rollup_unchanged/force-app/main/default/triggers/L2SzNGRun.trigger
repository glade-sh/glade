trigger L2SzNGRun on L2SzNG__c (before update, after update) {
    L2Sz.parent('G', Trigger.isBefore, Trigger.old, Trigger.new);
}
