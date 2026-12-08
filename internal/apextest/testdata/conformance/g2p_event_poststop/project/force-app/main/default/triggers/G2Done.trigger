trigger G2Done on G2Done__e (after insert) {
    for (G2Done__e event : Trigger.new) {
        if (event.Note__c == 'future') { G2DoneJob.later(); }
        else { System.enqueueJob(new G2DoneJob()); }
    }
}
