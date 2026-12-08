for (Probe__ChangeEvent item : Trigger.new) { if (item.Marker__c == 'captured') insert new Account(Name='P1 CDC audit'); }
