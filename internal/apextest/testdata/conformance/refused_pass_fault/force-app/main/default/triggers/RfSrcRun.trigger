trigger RfSrcRun on RfSrc__c (before insert, after insert) { RfState.log.add((Trigger.isBefore ? 'SB' : 'SA') + Trigger.size); }
