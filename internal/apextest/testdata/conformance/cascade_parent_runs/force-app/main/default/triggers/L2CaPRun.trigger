trigger L2CaPRun on L2CaP__c (before update) {
    L2Ca.run('P', Trigger.old, Trigger.new);
}
