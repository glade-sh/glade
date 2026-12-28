trigger L2OrLogRun on L2OrLog__c (before insert) {
    L2Or.run('Log', Trigger.isBefore, Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N', Trigger.old, Trigger.new, Trigger.oldMap, Trigger.newMap);
}
