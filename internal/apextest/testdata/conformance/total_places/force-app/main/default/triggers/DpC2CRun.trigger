trigger DpC2CRun on DpC2C__c (before insert, before update, after insert, after update) { DpLog.run('C', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
