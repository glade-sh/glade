trigger RqCRun on RqC__c (before insert, before update, after insert, after update) { RqLog.run('C', Trigger.isBefore, Trigger.isInsert, Trigger.new); }
