trigger FwKidRun on FwKid__c (before delete, before update) { FgState.log.add((Trigger.isDelete ? 'D' : 'U') + Trigger.size); }
