trigger L2SzSGRun on L2SzSG__c (before update, after update) {
    L2Sz.parent('G', Trigger.isBefore, Trigger.old, Trigger.new);
}
