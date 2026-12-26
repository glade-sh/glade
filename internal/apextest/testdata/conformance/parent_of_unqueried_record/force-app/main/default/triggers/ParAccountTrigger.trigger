trigger ParAccountTrigger on Account (before insert, after insert, before update, after update, before delete, after delete, after undelete) {
    if (ParSeen.active && ParSeen.act == 'none' && Trigger.new != null) {
        ParSeen.rows.add(String.valueOf(Trigger.operationType).toLowerCase().replace('_', ' ') + ' in the trigger itself: ' + Trigger.new[0].Parent.Name + ' ' + (Trigger.new[0].Parent == null));
    }
    ParSeen.fire(Trigger.operationType, Trigger.new, Trigger.old, Trigger.newMap, Trigger.oldMap);
}
