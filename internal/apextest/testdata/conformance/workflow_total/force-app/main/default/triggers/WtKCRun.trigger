trigger WtKCRun on WtKC__c (before insert, before update, after insert, after update) { WtLog.run('K', 'C', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
