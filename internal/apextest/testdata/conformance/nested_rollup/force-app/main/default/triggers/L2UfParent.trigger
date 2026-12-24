trigger L2UfParent on L2NrParent__c (before update, after update) {
    L2NrLog.parent(Trigger.isBefore, Trigger.old, Trigger.new);
}
