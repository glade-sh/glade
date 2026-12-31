trigger FoContactRun on Contact (before update, after update, before delete, after delete) { FoState.run('C', Trigger.isBefore, Trigger.isDelete, Trigger.old, Trigger.new); }
