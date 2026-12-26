trigger L2SvSNGRun on L2SvSNG__c (before update, after update) {
    L2Sv.parent('G', Trigger.isBefore, Trigger.old, Trigger.new);
}
