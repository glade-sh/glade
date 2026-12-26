trigger CallTrigger on Account (before insert, after insert, before update, after update, before delete, after delete, after undelete) {
    List<Account> shown = Trigger.isDelete ? Trigger.old : Trigger.new;
    CallLog.calls.add((Trigger.isBefore ? 'before ' : 'after ') + Trigger.operationType + ' ' + shown.size() + ' (' + shown[0].Name + ' to ' + shown[shown.size() - 1].Name + ')');
}
