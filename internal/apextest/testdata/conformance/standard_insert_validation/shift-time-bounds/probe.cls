@IsTest
private class StandardInsertProbe {
    private static SObject make(String typeName, Map<String,Object> fields) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get(typeName);
        if (token == null) return null;
        SObject row = token.newSObject();
        for (String field : fields.keySet()) row.put(field, fields.get(field));
        return row;
    }

    private static String errors(Database.Error[] faults) {
        List<String> out = new List<String>();
        for (Database.Error fault : faults) {
            List<String> fields = fault.getFields();
            if (fields == null) fields = new List<String>();
            out.add(String.valueOf(fault.getStatusCode()) + '[' + String.join(fields, ',') + ']');
        }
        return String.join(out, '+');
    }

    private static String observe(String typeName, Map<String,Object> values, List<String> inspect) {
        try {
            SObject row = make(typeName, values);
            if (row == null) return 'OBJECT_UNAVAILABLE';
            Database.SaveResult result = Database.insert(row, false);
            if (!result.isSuccess()) return errors(result.getErrors());
            if (inspect.isEmpty()) return 'SUCCESS';
            Id rowId = result.getId();
            List<SObject> stored = Database.query('SELECT ' + String.join(inspect, ',')
                + ' FROM ' + typeName + ' WHERE Id = :rowId');
            List<String> observed = new List<String>();
            for (String field : inspect) {
                Object value = stored[0].get(field);
                if (field == 'Product2Id' && value != null) {
                    Id entryId = (Id) values.get('PricebookEntryId');
                    value = value == [SELECT Product2Id FROM PricebookEntry WHERE Id = :entryId].Product2Id
                        ? 'derived-product' : 'different-product';
                }
                observed.add(field + '=' + String.valueOf(value));
            }
            return 'SUCCESS:' + String.join(observed, ',');
        } catch (Exception e) {
            return 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage();
        }
    }

    @IsTest static void probe() {
        Map<String,String> observations = new Map<String,String>();
        observations.put('both_omitted', observe('Shift', new Map<String,Object>{}, new List<String>{'StartTime', 'EndTime'}));
        observations.put('start_omitted', observe('Shift', new Map<String,Object>{'EndTime'=>Datetime.newInstanceGmt(2034,3,3,12,0,0)}, new List<String>{'StartTime', 'EndTime'}));
        observations.put('end_omitted', observe('Shift', new Map<String,Object>{'StartTime'=>Datetime.newInstanceGmt(2034,3,3,10,0,0)}, new List<String>{'StartTime', 'EndTime'}));
        observations.put('control', observe('Shift', new Map<String,Object>{'StartTime'=>Datetime.newInstanceGmt(2034,3,3,10,0,0), 'EndTime'=>Datetime.newInstanceGmt(2034,3,3,12,0,0)}, new List<String>{'StartTime', 'EndTime'}));
        Shift missingBoth = new Shift();
        Shift missingStart = new Shift(EndTime = Datetime.newInstanceGmt(2034,3,3,12,0,0));
        try {
            insert missingBoth;
        } catch (DmlException e) {
            observations.put('single_exception_rows', e.getNumDml() + ':' + e.getDmlIndex(0)
                + ':' + String.join(e.getDmlFieldNames(0), ','));
        }
        try {
            Database.insert(new List<Shift>{missingBoth, missingStart}, true);
        } catch (DmlException e) {
            List<String> failures = new List<String>();
            for (Integer i = 0; i < e.getNumDml(); i++) {
                failures.add(e.getDmlIndex(i) + ':' + String.join(e.getDmlFieldNames(i), ','));
            }
            observations.put('list_exception_rows', e.getNumDml() + ':' + String.join(failures, '+'));
        }
        System.assert(false, 'CAPTURE|' + JSON.serialize(observations));
    }
}
