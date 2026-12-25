trigger CasOutTrigger on CasOut__c (before update, after update, before delete, after delete, after undelete) {
    CasLog.event('CasOut__c', (Trigger.isBefore ? 'before ' : 'after ') + Trigger.operationType.name().substringAfter('_').toLowerCase(), Trigger.old, Trigger.new);
}
