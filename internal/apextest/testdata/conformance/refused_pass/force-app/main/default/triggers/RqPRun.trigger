trigger RqPRun on RqP__c (before insert, before update, after insert, after update) { RqLog.run('P', Trigger.isBefore, Trigger.isInsert, Trigger.new); }
