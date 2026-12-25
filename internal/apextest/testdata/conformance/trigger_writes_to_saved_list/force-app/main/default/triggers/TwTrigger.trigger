trigger TwTrigger on Account (before insert, before update, before delete, after insert, after update, after delete) {
    TwOwn.swapped(Trigger.isBefore);
    if (TwRun.rows != null) {
        TwRun.fire(Trigger.isBefore, Trigger.isDelete ? Trigger.old : Trigger.new);
    }
}
