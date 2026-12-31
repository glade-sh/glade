trigger WmRowTrigger on WmRow__c (before insert, after insert, before update, after update) {
    Integer done = [SELECT count() FROM WmRow__c WHERE Val__c != null];
    WmLog.add((Trigger.isBefore ? 'b' : 'a') + (Trigger.isInsert ? 'i' : 'u') + Trigger.size + '[' + done + ']');
}
