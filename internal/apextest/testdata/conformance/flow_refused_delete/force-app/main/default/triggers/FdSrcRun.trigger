trigger FdSrcRun on FdSrc__c (before delete, after delete) { FgState.log.add((Trigger.isBefore ? 'SB' : 'SA') + Trigger.size); }
