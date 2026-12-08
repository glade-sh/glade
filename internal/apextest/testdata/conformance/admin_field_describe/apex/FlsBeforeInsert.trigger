trigger FlsBeforeInsertAPIVER on CapObj__c (before insert) {
    for (CapObj__c record : Trigger.new) {
        if (record.Name == 'Trigger APIVER') {
            FlsTriggerHelperAPIVER.flags = FlsTriggerHelperAPIVER.describeOptional();
        }
    }
}
