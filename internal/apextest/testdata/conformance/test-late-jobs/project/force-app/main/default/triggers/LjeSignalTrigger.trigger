trigger LjeSignalTrigger on LjeSignal__e (after insert) {
  for (LjeSignal__e s : Trigger.new) { LjeLog.act(s.Note__c); }
}
