trigger L2RgARun on L2RgA__c (before update, after update) {
    L2Rg.parent('A', Trigger.isBefore, Trigger.old, Trigger.new);
}
