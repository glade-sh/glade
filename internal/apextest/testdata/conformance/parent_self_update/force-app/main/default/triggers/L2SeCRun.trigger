trigger L2SeCRun on L2SeC__c (before insert, after insert, before update, after update, before delete, after delete, after undelete) {
    L2Se.run('C', Trigger.isBefore, Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.old, Trigger.new);
}
