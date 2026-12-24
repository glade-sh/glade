trigger L2RgTRun on L2RgT__c (before update, after update) {
    L2Rg.parent('T', Trigger.isBefore, Trigger.old, Trigger.new);
}
