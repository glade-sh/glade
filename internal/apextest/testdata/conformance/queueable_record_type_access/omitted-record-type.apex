Map<String,Schema.RecordTypeInfo> infos = WorkEntry__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName();
Schema.RecordTypeInfo open = infos.get('SampleOpen');
Schema.RecordTypeInfo restricted = infos.get('SampleRestricted');
Database.SaveResult sr = Database.insert(new WorkEntry__c(Name='anonymous omission'), false);
String selected = 'none';
if (sr.isSuccess()) {
    Id insertedId = sr.getId();
    WorkEntry__c row = [SELECT RecordTypeId FROM WorkEntry__c WHERE Id=:insertedId];
    selected = row.RecordTypeId == infos.get('SampleOpen').getRecordTypeId() ? 'SampleOpen' :
        (row.RecordTypeId == infos.get('SampleRestricted').getRecordTypeId() ? 'SampleRestricted' : 'other');
    delete row;
}
List<String> errors = new List<String>();
for (Database.Error err : sr.getErrors()) {
    errors.add(String.valueOf(err.getStatusCode()) + '[' + String.join(err.getFields(), ',') + ']');
}
System.debug(LoggingLevel.ERROR, 'WORKENTRY_ROW|' + String.join(new List<String>{
    'anonymous', 'omitted', open.isDefaultRecordTypeMapping() ? 'subject' : 'original',
    String.valueOf(open.isActive()), String.valueOf(restricted.isActive()),
    String.valueOf(open.isAvailable()), String.valueOf(restricted.isAvailable()),
    String.valueOf(open.isDefaultRecordTypeMapping()), String.valueOf(restricted.isDefaultRecordTypeMapping()),
    String.valueOf(sr.isSuccess()), String.valueOf(errors.size()), String.join(errors, ','), selected
}, '|'));
