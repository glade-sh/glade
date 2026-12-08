trigger EvTrig on Evt__e (after insert) {
    for (Evt__e e : Trigger.new) { EvProbe.onEvent(e.Note__c); }
}
