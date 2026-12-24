trigger L2RgRRun on L2RgR__c (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    L2Rg.rows('R', Trigger.isBefore, Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.isDelete ? Trigger.old : Trigger.new);
}
