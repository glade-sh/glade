trigger CasATrigger on CasA__c (before update, after update, before delete, after delete, after undelete) {
    CasLog.event('CasA__c', (Trigger.isBefore ? 'before ' : 'after ') + Trigger.operationType.name().substringAfter('_').toLowerCase(), Trigger.old, Trigger.new);
}
