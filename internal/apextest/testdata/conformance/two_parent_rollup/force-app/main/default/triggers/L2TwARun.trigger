trigger L2TwARun on L2TwA__c (before update, after update) {
    L2TwLog.parent('A', Trigger.isBefore, Trigger.old, Trigger.new);
}
