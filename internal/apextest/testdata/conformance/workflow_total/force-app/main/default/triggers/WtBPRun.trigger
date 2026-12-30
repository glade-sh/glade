trigger WtBPRun on WtBP__c (before insert, before update, after insert, after update) { WtLog.run('B', 'P', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
