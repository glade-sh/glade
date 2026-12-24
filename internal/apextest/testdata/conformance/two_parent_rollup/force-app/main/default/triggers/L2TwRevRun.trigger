trigger L2TwRevRun on L2TwRev__c (after insert, after update, after delete) {
    L2TwLog.next(Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : 'D');
}
