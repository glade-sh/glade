trigger FvParRun on FvPar__c (before delete, after delete) { FvState.add('P', Trigger.isBefore, Trigger.size); }
