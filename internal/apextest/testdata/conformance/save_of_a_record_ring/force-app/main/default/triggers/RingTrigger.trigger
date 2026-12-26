trigger RingTrigger on Account (before insert, before update, after update) {
    if (Ring.act != null) {
        for (Account a : Trigger.new) {
            Ring.seen += Trigger.operationType + ' ' + a.Name + ' Parent ' + (a.Parent == null ? 'null' : 'there') + ' ParentId ' + (a.ParentId == null ? 'null' : 'there') + '; ';
        }
        if (Ring.act == 'addError') {
            Trigger.new[0].addError('refused');
        }
        if (Ring.act == 'nameItself' && Trigger.isBefore) {
            Trigger.new[0].Parent = Trigger.new[0];
        }
        if (Ring.act == 'nameEachOther' && Trigger.isBefore) {
            Trigger.new[0].Parent = Trigger.new[1];
            Trigger.new[1].Parent = Trigger.new[0];
        }
    }
}
