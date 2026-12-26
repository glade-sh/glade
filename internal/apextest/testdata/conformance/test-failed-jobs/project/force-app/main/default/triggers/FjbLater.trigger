trigger FjbLater on FjbLater__e (after insert) {
  for (FjbLater__e s : Trigger.new) { FjbLog.seen.add('event ' + s.Note__c); insert new Account(Name = 'event' + s.Note__c); }
}
