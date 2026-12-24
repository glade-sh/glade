trigger L2TwTopRun on L2TwTop__c (before update, after update) {
    L2TwLog.parent('T', Trigger.isBefore, Trigger.old, Trigger.new);
}
