trigger OrdTrigger on Account (before update, before delete, after update, after delete) {
    OrdLog.add((Trigger.isBefore ? 'before' : 'after') + (Trigger.isDelete ? ' delete' : ' update'), Trigger.isDelete ? Trigger.old : Trigger.new);
}
