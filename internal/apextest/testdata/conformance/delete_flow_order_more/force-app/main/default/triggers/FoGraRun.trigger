trigger FoGraRun on FoGra__c (before update, after update, before delete, after delete) { FoState.run('G', Trigger.isBefore, Trigger.isDelete, Trigger.old, Trigger.new); }
