trigger OwnTrigger on Account (before insert, after insert, before update, after update) {
    if (Own.act != null) {
        Own.called(Trigger.isBefore ? 'before' : 'after', Trigger.new);
    }
}
