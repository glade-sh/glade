trigger HeapSignals on HeapSignal__e (after insert) {
    for (HeapSignal__e signal : Trigger.new) { HeapWindowJob.note(signal.Text__c); }
}
