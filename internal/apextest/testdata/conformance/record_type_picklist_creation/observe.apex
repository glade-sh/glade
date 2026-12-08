Map<String, Schema.RecordTypeInfo> infos = ChoiceProbe__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName();
Map<Id, String> names = new Map<Id, String>();
Map<String, Boolean> defaults = new Map<String, Boolean>();
for (Schema.RecordTypeInfo info : infos.values()) {
    names.put(info.getRecordTypeId(), info.getDeveloperName());
    defaults.put(info.getDeveloperName(), info.isDefaultRecordTypeMapping());
}
Savepoint checkpoint = Database.setSavepoint();
for (String selector : selectors) {
    Id rt = selector == 'omitted' ? null : infos.get(selector).getRecordTypeId();
    for (String operation : operations) {
        Map<String, Object> row = new Map<String, Object>{
            'selector' => selector, 'operation' => operation, 'defaultMapping' => defaults
        };
        try {
            ChoiceProbe__c record;
            if (operation == 'loadDefaults') {
                record = (ChoiceProbe__c) ChoiceProbe__c.SObjectType.newSObject(rt, true);
            } else if (operation == 'constructor' && rt != null) {
                record = new ChoiceProbe__c(RecordTypeId=rt);
            } else {
                record = new ChoiceProbe__c();
                if (rt != null) record.RecordTypeId = rt;
            }
            row.put('beforeValue', record.Choice__c);
            row.put('beforePopulated', record.getPopulatedFieldsAsMap().containsKey('Choice__c'));
            row.put('beforeType', names.get(record.RecordTypeId));
            record.Name = 'Observation';
            Database.SaveResult saved = Database.insert(record, false);
            row.put('afterValue', record.Choice__c);
            if (saved.isSuccess()) {
                ChoiceProbe__c stored = [SELECT Choice__c, RecordTypeId FROM ChoiceProbe__c WHERE Id = :record.Id];
                row.put('storedValue', stored.Choice__c);
                row.put('storedType', names.get(stored.RecordTypeId));
            } else {
                Database.Error err = saved.getErrors()[0];
                row.put('error', String.valueOf(err.getStatusCode()));
                row.put('message', err.getMessage().replaceAll('(?i)\\b[a-z0-9]{15}(?:[a-z0-9]{3})?\\b', '<id>'));
                row.put('fields', err.getFields());
            }
        } catch (Exception e) {
            row.put('exception', e.getTypeName());
            row.put('message', e.getMessage().replaceAll('(?i)\\b[a-z0-9]{15}(?:[a-z0-9]{3})?\\b', '<id>'));
        }
        String observation = 'OBS|' + JSON.serialize(row);
        System.debug(LoggingLevel.ERROR, observation);
        if (Test.isRunningTest()) System.assert(false, observation);
    }
}
Database.rollback(checkpoint);
