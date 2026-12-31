trigger BsRun on BsRow__c (before insert, before update, after insert, after update) {
    BsLog.events += ' ' + (Trigger.isBefore ? 'B' : 'A') + (Trigger.isInsert ? 'I' : 'U') + Trigger.size; BsLog.runs += Trigger.size;
}
