trigger EvTrig on Evt__e (after insert) {
    for (Evt__e event : Trigger.new) {
        EvProbe.record(event.Note__c + ':trigger');
        EvProbe.fut(event.Note__c + ':future');
    }
}
