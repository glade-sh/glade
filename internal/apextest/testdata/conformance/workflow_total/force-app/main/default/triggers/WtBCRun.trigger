trigger WtBCRun on WtBC__c (before insert, before update, after insert, after update) { WtLog.run('B', 'C', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
