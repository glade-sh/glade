trigger L2TwBRun on L2TwB__c (before update, after update) {
    L2TwLog.parent('B', Trigger.isBefore, Trigger.old, Trigger.new);
}
