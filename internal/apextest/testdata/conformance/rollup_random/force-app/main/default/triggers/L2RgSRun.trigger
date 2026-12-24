trigger L2RgSRun on L2RgS__c (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    L2Rg.rows('S', Trigger.isBefore, Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.isDelete ? Trigger.old : Trigger.new);
}
