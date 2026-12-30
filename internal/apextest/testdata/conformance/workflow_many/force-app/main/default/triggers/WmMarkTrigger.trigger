trigger WmMarkTrigger on WmMark__c (before insert, after insert) { WmLog.add('M' + (Trigger.isBefore ? 'b' : 'a') + Trigger.size); }
