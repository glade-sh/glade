trigger CasGTrigger on CasG__c (before update, after update, before delete, after delete, after undelete) {
    CasLog.event('CasG__c', (Trigger.isBefore ? 'before ' : 'after ') + Trigger.operationType.name().substringAfter('_').toLowerCase(), Trigger.old, Trigger.new);
}
