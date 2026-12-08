trigger ChunkDiagnosticTrigger on Account (before insert, after insert, before update, after update) {
    for (Account row : Trigger.new) {
        if ((Trigger.isBefore && row.Name == 'Before chunk fault') ||
            (Trigger.isAfter && row.Name == 'After chunk fault')) {
            Integer fault = 1 / 0;
        }
    }
}
