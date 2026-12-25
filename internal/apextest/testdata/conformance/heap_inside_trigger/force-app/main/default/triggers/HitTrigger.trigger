trigger HitTrigger on Account (before insert, after insert, before update, after update) {
    Integer now = Limits.getHeapSize();
    if (HitSeen.active) {
        if (HitSeen.refuse && Trigger.isBefore && Trigger.new[0].Name == 'row 0') {
            Trigger.new[0].addError('refused');
        }
        HitSeen.figures.add(now);
        HitSeen.calls.add((Trigger.isBefore ? 'b' : 'a') + Trigger.new.size());
    }
}
