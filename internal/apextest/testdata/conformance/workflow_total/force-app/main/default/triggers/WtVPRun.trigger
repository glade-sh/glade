trigger WtVPRun on WtVP__c (before insert, before update, after insert, after update) { WtLog.run('V', 'P', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
