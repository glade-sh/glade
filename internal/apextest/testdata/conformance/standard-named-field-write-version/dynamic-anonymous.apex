Savepoint fgDmlCaptureSavepoint = Database.setSavepoint();
// Execute separately from constructor probes so compile rejection is observable.
Map<String,Object> results = new Map<String,Object>();
for (String objectName : new List<String>{'AccountHistory','EventLogFile'}) {
    try {
        SObject row = Schema.getGlobalDescribe().get(objectName).newSObject();
        if (objectName == 'AccountHistory') row.put('Field', 'Name');
        else row.put('LogDate', Datetime.newInstanceGMT(2026, 1, 1, 0, 0, 0));
        results.put(objectName, 'accepted');
    } catch (Exception ex) { results.put(objectName, ex.getTypeName()+':'+ex.getMessage()); }
}
System.debug('OBSERVED|' + EncodingUtil.base64Encode(Blob.valueOf(JSON.serialize(results))));

Database.rollback(fgDmlCaptureSavepoint);
