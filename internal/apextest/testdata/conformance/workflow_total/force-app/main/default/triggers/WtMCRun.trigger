trigger WtMCRun on WtMC__c (before insert, before update, after insert, after update) { WtLog.run('M', 'C', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
