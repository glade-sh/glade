trigger FoSrcRun on FoSrc__c (before update, after update, before delete, after delete) { FoState.run('S', Trigger.isBefore, Trigger.isDelete, Trigger.old, Trigger.new); }
