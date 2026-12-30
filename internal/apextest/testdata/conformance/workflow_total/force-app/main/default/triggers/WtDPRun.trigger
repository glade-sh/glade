trigger WtDPRun on WtDP__c (before insert, before update, after insert, after update) { WtLog.run('D', 'P', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
