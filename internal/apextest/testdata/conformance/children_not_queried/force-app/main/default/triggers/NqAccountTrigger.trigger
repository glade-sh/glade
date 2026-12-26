trigger NqAccountTrigger on Account (before insert, after insert, before update, after update, before delete, after delete, after undelete) {
    if (Nq.watched) {
        String at = (Trigger.isBefore ? 'before ' : 'after ') + Trigger.operationType.name().substringAfter('_').toLowerCase();
        if (Trigger.new != null) {
            Nq.seen += Nq.reads(at + ' new', Trigger.new[0]);
        }
        if (Trigger.old != null) {
            Nq.seen += Nq.reads(at + ' old', Trigger.old[0]);
        }
        if (Trigger.newMap != null) {
            Nq.seen += Nq.reads(at + ' newMap', Trigger.newMap.values()[0]);
        }
    }
}
