trigger WtFCRun on WtFC__c (before insert, before update, after insert, after update) { WtLog.run('F', 'C', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
