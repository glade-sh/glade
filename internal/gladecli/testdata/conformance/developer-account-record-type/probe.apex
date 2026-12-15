Map<String,Object> result = new Map<String,Object>();
Schema.RecordTypeInfo customType = Account.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName().get('LgAcct');
result.put('customAvailable', customType.isAvailable());
for (String mode : new List<String>{'omitted','null','ungranted'}) {
    Account row = new Account(Name = 'Synthetic Account');
    if (mode == 'null') row.RecordTypeId = null;
    if (mode == 'ungranted') row.RecordTypeId = customType.getRecordTypeId();
    Database.SaveResult saved = Database.insert(row, false);
    if (saved.isSuccess()) {
        result.put(mode, [SELECT RecordTypeId FROM Account WHERE Id = :row.Id].RecordTypeId == null ? 'ok null' : 'ok assigned');
    } else {
        result.put(mode, String.valueOf(saved.getErrors()[0].getStatusCode()));
    }
}
System.assert(false, 'PROBE_RESULT|' + JSON.serialize(result));
