trigger FoParRun on FoPar__c (before update, after update, before delete, after delete) { FoState.run('P', Trigger.isBefore, Trigger.isDelete, Trigger.old, Trigger.new); }
