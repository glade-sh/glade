trigger L2SvSXGRun on L2SvSXG__c (before update, after update) {
    L2Sv.parent('G', Trigger.isBefore, Trigger.old, Trigger.new);
}
