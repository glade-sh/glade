trigger FeLogRun on FeLog__c (after insert) { FeState.act(Trigger.size); }
