trigger FoLogRun on FoLog__c (before insert, after insert) { if (!Trigger.new[0].Name.startsWith('by ')) FoState.add((Trigger.isBefore ? 'LB(' : 'LA(') + FoState.names(Trigger.new) + ')'); }
