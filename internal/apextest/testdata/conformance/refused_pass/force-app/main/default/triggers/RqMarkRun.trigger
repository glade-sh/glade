trigger RqMarkRun on RqMark__c (before insert) { RqLog.run('K', true, true, Trigger.new); }
