trigger FoLeadRun on Lead (before update, after update, before delete, after delete) { FoState.run('L', Trigger.isBefore, Trigger.isDelete, Trigger.old, Trigger.new); }
