trigger L2FcBRun on L2FcB__c (before update, after update, before delete, after delete, after undelete) {
    L2FcLog.parent('B' + (Trigger.isBefore ? 'B' : 'A') + (Trigger.isUpdate ? '' : Trigger.isDelete ? 'D' : 'N'), Trigger.old, Trigger.new);
}
