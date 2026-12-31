trigger WtVCRun on WtVC__c (before insert, before update, after insert, after update) { WtLog.run('V', 'C', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
