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
                String text = String.valueOf(value);
                // Compare the integral control quantity independently of display scale.
                if (field == 'QuantityReturned' && text.endsWith('.0')) text = text.substring(0, text.length() - 2);
                observed.add(field + '=' + text);
            }
            return 'SUCCESS:' + String.join(observed, ',');
        } catch (Exception e) {
            return 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage();
        }
    }

    @IsTest static void probe() {
        ReturnOrder parent = new ReturnOrder();
        insert parent;
        Product2 product = new Product2(Name='G4 Willow', IsActive=true);
        insert product;
        Map<String,String> observations = new Map<String,String>();
        observations.put('parent_omitted', observe('ReturnOrderLineItem', new Map<String,Object>{'QuantityReturned'=>2, 'Product2Id'=>product.Id}, new List<String>{'QuantityReturned'}));
        observations.put('quantity_omitted', observe('ReturnOrderLineItem', new Map<String,Object>{'ReturnOrderId'=>parent.Id, 'Product2Id'=>product.Id}, new List<String>{'QuantityReturned'}));
        observations.put('control', observe('ReturnOrderLineItem', new Map<String,Object>{'ReturnOrderId'=>parent.Id, 'QuantityReturned'=>2, 'Product2Id'=>product.Id}, new List<String>{'QuantityReturned'}));
        System.assert(false, 'CAPTURE|' + JSON.serialize(observations));
    }
}
