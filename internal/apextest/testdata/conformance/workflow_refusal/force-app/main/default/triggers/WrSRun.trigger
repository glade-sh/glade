trigger WrSRun on WrS__c (before insert, before update, after insert, after update) { WrLog.run(Trigger.isBefore, Trigger.isInsert, Trigger.new, Trigger.oldMap); }
