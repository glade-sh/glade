trigger SeSaveRun on SeSave__c (before insert, after insert, before update, after update) { SeState.log.add((Trigger.isInsert ? 'I' : 'U') + (Trigger.isBefore ? 'B' : 'A') + Trigger.size); }
