trigger FrNodeRun on FrNode__c (before delete, after delete) { FnState.log.add((Trigger.isBefore ? 'B' : 'A') + Trigger.size); }
