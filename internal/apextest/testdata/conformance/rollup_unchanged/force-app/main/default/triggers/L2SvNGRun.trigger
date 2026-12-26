trigger L2SvNGRun on L2SvNG__c (before update, after update) {
    L2Sv.parent('G', Trigger.isBefore, Trigger.old, Trigger.new);
}
