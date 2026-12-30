trigger WtMarkRun on WtMark__c (before insert) { WtLog.add('K' + Trigger.size); }
