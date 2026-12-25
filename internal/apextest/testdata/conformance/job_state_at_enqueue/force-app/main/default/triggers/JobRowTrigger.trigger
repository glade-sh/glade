trigger JobRowTrigger on JobRow__c (after insert) {
    JobLater.call();
}
