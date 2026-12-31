trigger WtMPRun on WtMP__c (before insert, before update, after insert, after update) { WtLog.run('M', 'P', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
