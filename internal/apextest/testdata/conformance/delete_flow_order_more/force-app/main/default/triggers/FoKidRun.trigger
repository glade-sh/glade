trigger FoKidRun on FoKid__c (before update, after update, before delete, after delete) { FoState.run('K', Trigger.isBefore, Trigger.isDelete, Trigger.old, Trigger.new); }
