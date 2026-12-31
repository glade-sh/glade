trigger FvLogRun on FvLog__c (before insert, after insert) { FvState.add('L', Trigger.isBefore, Trigger.size); }
