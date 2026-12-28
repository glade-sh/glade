trigger WatchSide on Account (before insert, before update, before delete, after update) {
    Boolean after = Trigger.isAfter;
    SideLog.events += ' ' + (after ? 'a' : '') + (Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : 'D') + Trigger.size;
    if (after) return;
    for (Account row : Trigger.isDelete ? Trigger.old : Trigger.new) {
        if (SideLog.armed && row.Name.contains('bad')) row.addError('refused ' + row.Name);
        if (SideLog.armed && row.Name.contains('boom')) throw new SideLog.BoomException('thrown ' + row.Name);
    }
}
