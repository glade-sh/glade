public without sharing class GlaCaptureObs {
    public static SObject row(String objectName, Boolean loaded) {
        Schema.SObjectType kind = Schema.getGlobalDescribe().get(objectName.toLowerCase());
        return kind == null ? null : kind.newSObject(null, loaded);
    }

    public static String defaults(String objectName, List<String> observed) {
        SObject item = row(objectName, true);
        if (item == null) return objectName + ':OBJECT_ABSENT';
        Map<String, Object> values = item.getPopulatedFieldsAsMap();
        List<String> names = new List<String>(values.keySet());
        names.sort();
        List<String> result = new List<String>();
        for (String field : observed) {
            result.add(field + '=' + (values.containsKey(field) ? String.valueOf(values.get(field)) : '-'));
        }
        return objectName + ':fields=' + String.join(names, ',') + ':' + String.join(result, ',');
    }

    public static String lookup(String objectName, String fieldName, Boolean loaded) {
        SObject item = row(objectName, loaded);
        if (item == null) return 'OBJECT_ABSENT';
        Schema.SObjectField field = item.getSObjectType().getDescribe().fields.getMap().get(fieldName);
        if (field == null) return 'FIELD_ABSENT';
        Schema.DescribeFieldResult facts = field.getDescribe();
        String beforeValue = item.get(fieldName) == null ? 'null' : 'populated';
        String result = 'before=' + beforeValue + ',type=' + facts.getType()
            + ',required=' + (!facts.isNillable()) + ',createable=' + facts.isCreateable();
        try {
            item.put(fieldName, null);
        } catch (Exception ex) {
            return result + ',put=' + ex.getTypeName();
        }
        String afterValue = item.get(fieldName) == null ? 'null' : 'populated';
        return result + ',after=' + afterValue + ',insert=' + partial(new List<SObject>{item});
    }

    public static String error(DmlException ex) {
        List<String> parts = new List<String>();
        for (Integer index = 0; index < ex.getNumDml(); index++) {
            List<String> fields = ex.getDmlFieldNames(index);
            parts.add(ex.getDmlIndex(index) + '=' + String.valueOf(ex.getDmlType(index))
                + '/' + (fields == null ? '' : String.join(fields, ',')));
        }
        return String.join(parts, ';');
    }

    public static String statement(List<SObject> items) {
        try {
            insert items;
            return 'OK';
        } catch (DmlException ex) {
            return error(ex);
        }
    }

    public static String partial(List<SObject> items) {
        List<String> parts = new List<String>();
        try {
            for (Database.SaveResult result : Database.insert(items, false)) {
                if (result.isSuccess()) {
                    parts.add('OK');
                } else {
                    for (Database.Error failure : result.getErrors()) {
                        parts.add(String.valueOf(failure.getStatusCode()) + '/' + String.join(failure.getFields(), ','));
                    }
                }
            }
        } catch (DmlException ex) {
            return 'THROWN:' + error(ex);
        }
        return String.join(parts, ';');
    }

    public static List<SObject> transfers(Boolean firstLoaded, Boolean secondLoaded) {
        List<SObject> items = new List<SObject>();
        for (Boolean loaded : new List<Boolean>{firstLoaded, secondLoaded}) {
            SObject item = row('ProductTransfer', loaded);
            item.put('QuantitySent', 1);
            items.add(item);
        }
        return items;
    }

    public static List<SObject> territoryRows(Boolean typed) {
        SObject hours = row('OperatingHours', false);
        hours.put('Name', 'Local'); hours.put('TimeZone', 'America/Los_Angeles');
        insert hours;
        SObject zone = row('ServiceTerritory', false);
        zone.put('Name', 'Cove'); zone.put('OperatingHoursId', hours.Id);
        insert zone;
        SObject member = row('ServiceTerritoryMember', false);
        member.put('ServiceTerritoryId', zone.Id); member.put('EffectiveStartDate', System.now());
        if (typed) {
            member.put('TerritoryType', 'Unknown'); member.put('Latitude', Decimal.valueOf('95')); member.put('Longitude', Decimal.valueOf('0'));
        }
        return new List<SObject>{member};
    }

    public static SObject sheet(Boolean cleared) {
        SObject item = row('EnhancedLetterhead', true);
        item.put('Name', 'Original sheet'); item.put('LetterheadHeader', 'Sample header');
        return cleared ? clearSheet(item) : item;
    }

    public static SObject clearSheet(SObject item) {
        item.clear(); item.put('Name', 'Reused sheet'); return item;
    }

    public static SObject copy(SObject item) { return item.clone(false, false, false, false); }
    public static List<SObject> deepCopies(List<SObject> items) { return items.deepClone(false, false, false); }
}
