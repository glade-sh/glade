trigger FoLknRun on FoLkn__c (before update, after update, before delete, after delete) { FoState.run('N', Trigger.isBefore, Trigger.isDelete, Trigger.old, Trigger.new); }
