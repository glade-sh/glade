trigger FoAccountRun on Account (before update, after update, before delete, after delete) { FoState.run('A', Trigger.isBefore, Trigger.isDelete, Trigger.old, Trigger.new); }
