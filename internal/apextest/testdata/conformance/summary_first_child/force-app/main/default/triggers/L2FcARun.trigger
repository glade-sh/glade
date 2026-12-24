trigger L2FcARun on L2FcA__c (before update, after update, before delete, after delete, after undelete) {
    L2FcLog.parent('A' + (Trigger.isBefore ? 'B' : 'A') + (Trigger.isUpdate ? '' : Trigger.isDelete ? 'D' : 'N'), Trigger.old, Trigger.new);
}
