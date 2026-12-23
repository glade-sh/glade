trigger L2UfMark on L2Mark__c (before insert, before update, after insert, after update) {
    L2UfLog.other('M', Trigger.isBefore, Trigger.isInsert, Trigger.new, false);
}
