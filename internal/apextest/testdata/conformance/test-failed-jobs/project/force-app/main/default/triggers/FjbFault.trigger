trigger FjbFault on BatchApexErrorEvent (after insert) {
  for (BatchApexErrorEvent s : Trigger.new) { FjbLog.seen.add('fault ' + s.Phase + ' ' + s.ExceptionType + (FjbLog.plans.containsKey('fault') ? ' ' + s.Message + ' ' + s.JobScope + ' ' + ('' + s.AsyncApexJobId).length() + ' ' + (s.StackTrace == null ? 0 : s.StackTrace.countMatches('Class.')) : '') + (FjbLog.plans.containsKey('trace') ? ' ' + s.StackTrace.replace('\n', '~') : '')); insert new Account(Name = 'fault' + s.Phase); }
}
