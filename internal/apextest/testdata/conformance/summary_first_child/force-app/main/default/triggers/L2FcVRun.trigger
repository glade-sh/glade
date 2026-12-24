trigger L2FcVRun on L2FcV__c (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    L2FcLog.rows((Trigger.isBefore ? 'B' : 'A') + (Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N'), Trigger.old, Trigger.new);
}
