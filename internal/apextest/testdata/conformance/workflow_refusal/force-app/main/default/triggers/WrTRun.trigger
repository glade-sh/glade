trigger WrTRun on WrT__c (before insert, before update, after insert, after update) { WrLog.run(Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
