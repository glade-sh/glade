trigger L2TwRowRun on L2TwRow__c (after insert, after update, after delete, after undelete) {
    L2TwLog.rows(Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.isDelete ? Trigger.old : Trigger.new);
}
