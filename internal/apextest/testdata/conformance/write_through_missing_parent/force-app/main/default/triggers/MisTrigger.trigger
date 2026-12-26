trigger MisTrigger on Account (before insert, after insert, before update, after update) {
    if (MisTriggerRows.place != null) {
        MisTriggerRows.fire((Trigger.isBefore ? 'before ' : 'after ') + (Trigger.isInsert ? 'insert' : 'update'), Trigger.new[0]);
    }
}
