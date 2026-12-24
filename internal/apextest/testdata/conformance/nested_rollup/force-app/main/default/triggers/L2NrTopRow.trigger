trigger L2NrTopRow on L2NrTop__c (before update, after update) {
    L2NrLog.top(Trigger.isBefore, Trigger.old, Trigger.new);
}
