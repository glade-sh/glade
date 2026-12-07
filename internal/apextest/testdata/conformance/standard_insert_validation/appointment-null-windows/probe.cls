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
        Account parent = new Account(Name='G4 Quartz');
        insert parent;
        Map<String,String> observations = new Map<String,String>();
        observations.put('earliest_only_parent_supplied', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>Datetime.newInstanceGmt(2034,3,3,10,0,0), 'ParentRecordId'=>parent.Id}, new List<String>{}));
        observations.put('earliest_only_parent_omitted', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>Datetime.newInstanceGmt(2034,3,3,10,0,0)}, new List<String>{}));
        observations.put('earliest_only_parent_null', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>Datetime.newInstanceGmt(2034,3,3,10,0,0), 'ParentRecordId'=>null}, new List<String>{}));
        observations.put('due_only_parent_supplied', observe('ServiceAppointment', new Map<String,Object>{'DueDate'=>Datetime.newInstanceGmt(2034,3,3,12,0,0), 'ParentRecordId'=>parent.Id}, new List<String>{}));
        observations.put('due_only_parent_omitted', observe('ServiceAppointment', new Map<String,Object>{'DueDate'=>Datetime.newInstanceGmt(2034,3,3,12,0,0)}, new List<String>{}));
        observations.put('due_only_parent_null', observe('ServiceAppointment', new Map<String,Object>{'DueDate'=>Datetime.newInstanceGmt(2034,3,3,12,0,0), 'ParentRecordId'=>null}, new List<String>{}));
        observations.put('both_null_parent_supplied', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>null, 'DueDate'=>null, 'ParentRecordId'=>parent.Id}, new List<String>{}));
        observations.put('both_null_parent_omitted', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>null, 'DueDate'=>null}, new List<String>{}));
        observations.put('both_null_parent_null', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>null, 'DueDate'=>null, 'ParentRecordId'=>null}, new List<String>{}));
        observations.put('earliest_null_parent_supplied', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>null, 'DueDate'=>Datetime.newInstanceGmt(2034,3,3,12,0,0), 'ParentRecordId'=>parent.Id}, new List<String>{}));
        observations.put('earliest_null_parent_omitted', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>null, 'DueDate'=>Datetime.newInstanceGmt(2034,3,3,12,0,0)}, new List<String>{}));
        observations.put('earliest_null_parent_null', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>null, 'DueDate'=>Datetime.newInstanceGmt(2034,3,3,12,0,0), 'ParentRecordId'=>null}, new List<String>{}));
        observations.put('due_null_parent_supplied', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>Datetime.newInstanceGmt(2034,3,3,10,0,0), 'DueDate'=>null, 'ParentRecordId'=>parent.Id}, new List<String>{}));
        observations.put('due_null_parent_omitted', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>Datetime.newInstanceGmt(2034,3,3,10,0,0), 'DueDate'=>null}, new List<String>{}));
        observations.put('due_null_parent_null', observe('ServiceAppointment', new Map<String,Object>{'EarliestStartTime'=>Datetime.newInstanceGmt(2034,3,3,10,0,0), 'DueDate'=>null, 'ParentRecordId'=>null}, new List<String>{}));
        System.assert(false, 'CAPTURE|' + JSON.serialize(observations));
    }
}
