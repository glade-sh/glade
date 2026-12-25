trigger CasParentTrigger on CasParent__c (before update, after update, before delete, after delete, after undelete) {
    CasLog.event('CasParent__c', (Trigger.isBefore ? 'before ' : 'after ') + Trigger.operationType.name().substringAfter('_').toLowerCase(), Trigger.old, Trigger.new);
}
