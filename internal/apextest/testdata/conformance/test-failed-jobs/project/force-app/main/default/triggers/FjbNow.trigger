trigger FjbNow on FjbNow__e (after insert) {
  for (FjbNow__e s : Trigger.new) { FjbLog.seen.add('now ' + s.Note__c); insert new Account(Name = 'now' + s.Note__c); }
}
