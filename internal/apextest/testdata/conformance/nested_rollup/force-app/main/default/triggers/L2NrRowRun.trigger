trigger L2NrRowRun on L2NrRow__c (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    L2NrLog.rows(Trigger.isBefore, Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.isDelete ? Trigger.old : Trigger.new);
}
