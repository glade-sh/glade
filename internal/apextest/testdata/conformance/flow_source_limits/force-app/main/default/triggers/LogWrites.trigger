trigger LogWrites on Account (before insert, before update, after update) {
    WriteLog.events += ' ' + (Trigger.isInsert ? 'I' : (Trigger.isBefore ? 'U' : 'A')) + Trigger.size;
    if (Trigger.isInsert) {
        for (Account row : Trigger.new) if (row.Name == 'selfSkip') row.addError('skip');
    }
}
