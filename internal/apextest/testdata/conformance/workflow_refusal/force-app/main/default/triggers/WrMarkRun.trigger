trigger WrMarkRun on WrMark__c (before insert) { WrLog.add('F' + Trigger.size); }
