trigger FzSrcRun on FzSrc__c (before insert, after insert, before delete, after delete) { FzState.add(Trigger.isDelete ? 'SD' : 'SI', Trigger.isBefore, Trigger.size); }
