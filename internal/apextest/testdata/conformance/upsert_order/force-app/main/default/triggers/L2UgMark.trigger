trigger L2UgMark on L2Mark__c (before delete, after undelete) {
    L2UfLog.events.add(Trigger.isDelete ? 'MBD' : 'MAR');
    L2UgLog.back(L2UfLog.outside);
}
