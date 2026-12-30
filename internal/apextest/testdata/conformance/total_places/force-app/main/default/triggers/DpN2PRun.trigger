trigger DpN2PRun on DpN2P__c (before insert, before update, after insert, after update) { DpLog.run('P', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
