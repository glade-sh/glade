@IsTest private class FieldNamesProbe {
    @IsTest static void runFields() {
        Map<String, Schema.SObjectType> objects = Schema.getGlobalDescribe();
        for (String name : new List<String>{'AssignedResource', 'CollaborationGroup', 'CommSubscriptionConsent', 'ContactPointConsent', 'Account'}) {
            Schema.SObjectType typ = objects.get(name);
            if (typ == null) {
                System.debug('FIELDS/' + name + '/null');
                continue;
            }
            Map<String, Schema.SObjectField> fields = typ.getDescribe().fields.getMap();
            List<String> names = new List<String>(fields.keySet());
            System.debug('FIELD-ORDER/' + name + '/' + JSON.serialize(names));
            List<String> canonical = new List<String>();
            for (Schema.SObjectField field : fields.values()) canonical.add(field.getDescribe().getName());
            System.debug('FIELD-NAMES/' + name + '/' + JSON.serialize(canonical));
            names.sort();
            System.debug('FIELDS/' + name + '/' + JSON.serialize(names));
            System.assert(fields.containsKey('Id'));
            System.assert(!fields.containsKey('G3MissingField__c'));
        }
    }
}
