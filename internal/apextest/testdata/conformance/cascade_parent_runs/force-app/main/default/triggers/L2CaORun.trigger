trigger L2CaORun on L2CaO__c (before update) {
    L2Ca.run('O', Trigger.old, Trigger.new);
}
