@IsTest private class EmptyInsertProbe {
    @IsTest static void probe() {
// Run in a disposable Developer scratch org. OBSERVED is the capture envelope.
Map<String,Object> results = new Map<String,Object>();
Account account = new Account(Name='DML Probe Account');
insert account;
Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
for (String objectName : new List<String>{'Entitlement','Idea'}) {
    if (!types.containsKey(objectName)) { results.put(objectName, 'object absent'); continue; }
    Schema.SObjectType token = types.get(objectName);
    Map<String,Schema.SObjectField> fields = token.getDescribe().fields.getMap();
    for (String shape : new List<String>{'empty','name-or-title','name-or-title-and-parent','title-body-status'}) {
        Map<String,Object> observed = new Map<String,Object>();
        try {
        SObject row = token.newSObject();
        if (shape != 'empty') {
            String fieldName = objectName == 'Entitlement' ? 'Name' : 'Title';
            if (fields.containsKey(fieldName)) row.put(fieldName, 'DML Probe');
        }
        if (objectName == 'Entitlement' && shape == 'name-or-title-and-parent' && fields.containsKey('AccountId')) row.put('AccountId', account.Id);
        if (objectName == 'Idea' && shape == 'title-body-status') {
            if (fields.containsKey('Body')) row.put('Body', 'Probe body');
            if (fields.containsKey('Status')) {
                for (Schema.PicklistEntry option : fields.get('Status').getDescribe().getPicklistValues()) {
                    if (option.isActive()) { row.put('Status', option.getValue()); break; }
                }
            }
        }
        insert row; observed.put('outcome','inserted'); }
        catch (DmlException ex) {
            observed.put('outcome', 'DmlException');
            observed.put('status', String.valueOf(ex.getDmlStatusCode(0)));
            observed.put('message', ex.getDmlMessage(0));
            List<String> fieldNames = new List<String>(); for (Schema.SObjectField f : ex.getDmlFields(0)) fieldNames.add(f.getDescribe().getName()); observed.put('fields', fieldNames);
        } catch (Exception ex) { observed.put('outcome', ex.getTypeName()); observed.put('message', ex.getMessage()); }
        results.put(objectName + '.' + shape, observed);
    }
}
System.assert(false, 'OBSERVED|' + EncodingUtil.base64Encode(Blob.valueOf(JSON.serialize(results))));

    }
}
