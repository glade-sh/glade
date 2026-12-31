trigger WtFPRun on WtFP__c (before insert, before update, after insert, after update) { WtLog.run('F', 'P', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
