trigger WatchSaves on Account (before insert, before update, before delete) {
    SaveWatch.events += (Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : 'D') + Trigger.size;
    if (Trigger.isInsert && SaveWatch.reject) {
        for (Account a : Trigger.new) if (a.Name == 'second') a.addError('refused');
    }
}
