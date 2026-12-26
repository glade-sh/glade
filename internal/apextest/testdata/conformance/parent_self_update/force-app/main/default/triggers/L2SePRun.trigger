trigger L2SePRun on L2SeP__c (before update, after update) {
    L2Se.run('P', Trigger.isBefore, Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.old, Trigger.new);
}
