trigger OverlapTrigger on Evt__e (after insert) {
    for (Evt__e event : Trigger.new) { OverlapUpdate.run(event.Note__c); }
}
