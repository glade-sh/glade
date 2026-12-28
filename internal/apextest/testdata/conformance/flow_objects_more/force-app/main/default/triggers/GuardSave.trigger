trigger GuardSave on Account (before insert, before update, before delete) {
    for (Account a : Trigger.isDelete ? Trigger.old : Trigger.new) {
        SaveChecks.events += Trigger.isDelete ? 'D' : (Trigger.isUpdate ? 'U' : 'I');
        if (SaveChecks.refuse) a.addError('stop');
    }
}
