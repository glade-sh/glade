trigger FoLkcRun on FoLkc__c (before update, after update, before delete, after delete) { FoState.run('C', Trigger.isBefore, Trigger.isDelete, Trigger.old, Trigger.new); }
