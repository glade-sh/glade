trigger ObserveChild on Contact (before update, before delete) {
    ReadLog.calls += ' ' + (Trigger.isUpdate ? 'U' : 'D') + Trigger.size;
}
