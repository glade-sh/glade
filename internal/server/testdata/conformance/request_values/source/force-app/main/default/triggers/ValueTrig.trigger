trigger ValueTrig on ValueTrig__c (before insert, before update) {
    for (ValueTrig__c r : Trigger.new) {
        r.Seen__c = (Trigger.isInsert ? 'insert' : 'update') + '|' + ValueKind.of(r);
    }
}
