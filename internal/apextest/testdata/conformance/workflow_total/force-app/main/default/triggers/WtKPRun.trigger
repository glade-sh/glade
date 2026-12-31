trigger WtKPRun on WtKP__c (before insert, before update, after insert, after update) { WtLog.run('K', 'P', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
