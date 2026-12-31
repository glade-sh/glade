trigger WtDCRun on WtDC__c (before insert, before update, after insert, after update) { WtLog.run('D', 'C', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
