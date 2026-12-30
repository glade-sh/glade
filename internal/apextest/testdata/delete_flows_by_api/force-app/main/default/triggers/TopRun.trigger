trigger TopRun on Top__c (before update) { TopLog.updates += Trigger.size; }
