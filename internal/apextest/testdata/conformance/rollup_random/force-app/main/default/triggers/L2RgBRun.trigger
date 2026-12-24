trigger L2RgBRun on L2RgB__c (before update, after update) {
    L2Rg.parent('B', Trigger.isBefore, Trigger.old, Trigger.new);
}
