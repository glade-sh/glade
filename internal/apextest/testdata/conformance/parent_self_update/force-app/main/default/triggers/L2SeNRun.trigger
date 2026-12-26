trigger L2SeNRun on L2SeN__c (before insert, after insert, before update, after update, before delete, after delete, after undelete) {
    L2Se.run('N', Trigger.isBefore, Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.old, Trigger.new);
}
