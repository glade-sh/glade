trigger FzLogRun on FzLog__c (before insert, after insert) { FzState.add('L', Trigger.isBefore, Trigger.size); }
