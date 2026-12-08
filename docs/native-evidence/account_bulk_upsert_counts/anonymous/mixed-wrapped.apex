Savepoint boundary = Database.setSavepoint();
insert new Account(Name='Before', ProbeExternalId__c='seed');
System.debug('PROBE|before|' + [SELECT COUNT() FROM Account WHERE ProbeExternalId__c IN ('seed','fresh')]);
Account[] requests = new Account[]{
    new Account(Name='Updated', ProbeExternalId__c='seed'),
    new Account(Name='New', ProbeExternalId__c='fresh')
};
BulkResultProbe68 service = new BulkResultProbe68();
service.save(requests);
Database.UpsertResult[] outcomes = service.outcomes;
System.debug('PROBE|service|' + service.succeeded + '|' + service.failed + '|' + service.created + '|' + service.updated);
System.debug('PROBE|sizes|' + requests.size() + '|' + outcomes.size());
for (Integer i = 0; i < outcomes.size(); i++) {
    System.debug('PROBE|input|' + requests[i].ProbeExternalId__c + '|' + outcomes[i].isSuccess() + '|' + outcomes[i].isCreated());
}
for (Account row : [SELECT ProbeExternalId__c, Name FROM Account WHERE ProbeExternalId__c IN ('seed','fresh') ORDER BY ProbeExternalId__c]) {
    System.debug('PROBE|row|' + row.ProbeExternalId__c + '|' + row.Name);
}
Database.rollback(boundary);
