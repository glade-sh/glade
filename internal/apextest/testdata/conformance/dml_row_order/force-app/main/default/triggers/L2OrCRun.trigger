trigger L2OrCRun on L2OrC__c (before update, before delete, after update, after delete, after undelete) {
    L2Or.run('C', Trigger.isBefore, Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.old, Trigger.new, Trigger.oldMap, Trigger.newMap);
}
