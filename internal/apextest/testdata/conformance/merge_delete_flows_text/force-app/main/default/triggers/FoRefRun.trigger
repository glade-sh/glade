trigger FoRefRun on FoRef__c (before update, after update) { FoState.add((Trigger.isBefore ? 'RUB(' : 'RUA(') + FoState.names(Trigger.new) + ')'); }
