trigger L2SeGRun on L2SeG__c (before update, after update) {
    L2Se.run('G', Trigger.isBefore, Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.old, Trigger.new);
}
