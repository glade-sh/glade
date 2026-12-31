trigger DpC0PRun on DpC0P__c (before insert, before update, after insert, after update) { DpLog.run('P', Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
