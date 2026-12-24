trigger L2UfRow on L2Row__c (before insert, before update, after insert, after update) {
    L2UgLog.refused = false; L2UfLog.row(Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.old, Trigger.newMap, Trigger.oldMap, Trigger.size);
    for (L2Row__c r : Trigger.new) {
        L2UfLog.act(Trigger.isBefore, r); L2UgLog.act(Trigger.isBefore, r);
        if (Trigger.isBefore && r.Mode__c == 'nob') r.addError('refused before');
        if (Trigger.isAfter && r.Mode__c == 'noa') r.addError('refused after');
        if (Trigger.isAfter && r.Mode__c == 'boom') throw new L2UfLog.BoomException('boom');
    }
}
