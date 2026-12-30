trigger DpN2CRun on DpN2C__c (before insert, before update, after insert, after update) { DpLog.run('C', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
