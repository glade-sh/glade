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
            return storedValues(typeName, result.getId(), inspect);
        } catch (Exception e) {
            return 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage();
        }
    }

    private static String storedValues(String typeName, Id rowId, List<String> inspect) {
        if (inspect.isEmpty()) return 'SUCCESS';
        List<SObject> stored = Database.query('SELECT ' + String.join(inspect, ',')
            + ' FROM ' + typeName + ' WHERE Id = :rowId');
        List<String> observed = new List<String>();
        for (String field : inspect) observed.add(field + '=' + String.valueOf(stored[0].get(field)));
        return 'SUCCESS:' + String.join(observed, ',');
    }

    private static String observeUpsert(String typeName, Map<String,Object> values, List<String> inspect) {
        try {
            SObject row = make(typeName, values);
            if (row == null) return 'OBJECT_UNAVAILABLE';
            Database.UpsertResult result = Database.upsert(row, false);
            return result.isSuccess() ? storedValues(typeName, result.getId(), inspect) : errors(result.getErrors());
        } catch (Exception e) {
            return 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage();
        }
    }

    @IsTest static void probe() {
        Map<String,String> observations = new Map<String,String>();
        observations.put('name_omitted', observe('Scorecard', new Map<String,Object>{}, new List<String>{'Name'}));
        observations.put('upsert_name_omitted', observeUpsert('Scorecard', new Map<String,Object>{}, new List<String>{}));
        observations.put('name_null', observe('Scorecard', new Map<String,Object>{'Name'=>null}, new List<String>{'Name'}));
        observations.put('upsert_name_null', observeUpsert('Scorecard', new Map<String,Object>{'Name'=>null}, new List<String>{}));
        observations.put('worktype_duration_omitted', observe('WorkType', new Map<String,Object>{'Name'=>'G4 Aspen'}, new List<String>{'DurationType', 'ShouldAutoCreateSvcAppt'}));
        observations.put('upsert_worktype_duration_omitted', observeUpsert('WorkType', new Map<String,Object>{'Name'=>'G4 Aspen'}, new List<String>{'DurationType', 'ShouldAutoCreateSvcAppt'}));
        observations.put('worktype_duration_null', observe('WorkType', new Map<String,Object>{'Name'=>'G4 Birch', 'EstimatedDuration'=>null}, new List<String>{'DurationType', 'ShouldAutoCreateSvcAppt'}));
        observations.put('upsert_worktype_duration_null', observeUpsert('WorkType', new Map<String,Object>{'Name'=>'G4 Birch', 'EstimatedDuration'=>null}, new List<String>{'DurationType', 'ShouldAutoCreateSvcAppt'}));
        observations.put('worktype_defaults_omitted', observe('WorkType', new Map<String,Object>{'Name'=>'G4 Cedar', 'EstimatedDuration'=>2}, new List<String>{'DurationType', 'ShouldAutoCreateSvcAppt'}));
        observations.put('upsert_worktype_defaults_omitted', observeUpsert('WorkType', new Map<String,Object>{'Name'=>'G4 Cedar', 'EstimatedDuration'=>2}, new List<String>{'DurationType', 'ShouldAutoCreateSvcAppt'}));
        observations.put('worktype_defaults_null', observe('WorkType', new Map<String,Object>{'Name'=>'G4 Dogwood', 'EstimatedDuration'=>2, 'DurationType'=>null, 'ShouldAutoCreateSvcAppt'=>null}, new List<String>{'DurationType', 'ShouldAutoCreateSvcAppt'}));
        observations.put('upsert_worktype_defaults_null', observeUpsert('WorkType', new Map<String,Object>{'Name'=>'G4 Dogwood', 'EstimatedDuration'=>2, 'DurationType'=>null, 'ShouldAutoCreateSvcAppt'=>null}, new List<String>{'DurationType', 'ShouldAutoCreateSvcAppt'}));
        System.assert(false, 'CAPTURE|' + JSON.serialize(observations));
    }
}
