trigger HeapWrites on Lead (before insert, after insert, before update, after update) {
    HeapWritesHolder.kept.addAll(Trigger.new);
    if (Trigger.isBefore) {
        for (Lead person : Trigger.new) {
            person.Description = 'Seen ' + 'x'.repeat(HeapWritesHolder.kept.size());
        }
    } else {
        HeapWritesHolder.keptById.putAll(Trigger.newMap);
    }
}
