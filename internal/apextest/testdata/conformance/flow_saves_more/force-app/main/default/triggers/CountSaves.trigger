trigger CountSaves on Account (before insert, before update, before delete) {
    SaveTrace.events += ' ' + (Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : 'D') + Trigger.size;
    if (SaveTrace.refuse) {
        if (Trigger.isDelete) Trigger.old[0].addError('stop');
        else Trigger.new[0].addError('stop');
    }
}
