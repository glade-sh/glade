trigger L2ChAccountRun on Account (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    L2Ch.seen((Trigger.isBefore ? 'B' : 'A') + (Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N'), Trigger.isDelete ? Trigger.old : Trigger.new, Trigger.size);
}
