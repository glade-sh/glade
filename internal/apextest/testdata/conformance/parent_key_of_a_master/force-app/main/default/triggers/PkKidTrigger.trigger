trigger PkKidTrigger on PkKid__c (before insert, before update, after update) {
    for (PkKid__c k : Trigger.new) { if (Trigger.isInsert) { k.Seen__c = 'bi Par__c ' + (k.Par__c == null ? 'null' : 'set') + ' Par__r ' + (k.Par__r == null ? 'null' : 'set'); continue; }
        String s = 'Par__c ' + (k.Par__c == null ? 'null' : 'set') + ' ' + (k.Par__c == Trigger.oldMap.get(k.Id).Par__c ? 'same' : 'changed') + ' Par__r ' + (k.Par__r == null ? 'null' : 'set');
        if (Trigger.isBefore) k.Seen__c = 'bu ' + s; else PkLog.l.add('au ' + s); }
}
