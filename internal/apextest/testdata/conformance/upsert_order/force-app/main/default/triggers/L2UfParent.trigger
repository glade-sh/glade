trigger L2UfParent on L2Parent__c (before insert, before update, after insert, after update) {
    L2UfLog.other('P', Trigger.isBefore, Trigger.isInsert, Trigger.new, true); L2UgLog.parent(Trigger.isBefore, Trigger.new);
}
