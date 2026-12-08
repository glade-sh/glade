@IsTest
private class ProbeStatusCountTest {
    @IsTest static void captureUpdateCount() {
        List<Account> accounts = new List<Account>{
            new Account(Name='Status count A'), new Account(Name='Status count B')
        };
        insert accounts;
        Set<Id> ids = new Set<Id>{accounts[0].Id, accounts[1].Id};
        RestContext.request = new RestRequest();
        RestContext.request.httpMethod = 'PATCH';
        RestContext.request.requestURI = '/SyntheticStatusCount/Updated';
        RestContext.request.addParameter('mode', 'count');
        RestContext.request.requestBody = Blob.valueOf(JSON.serialize(
            new List<Id>{accounts[0].Id, null, accounts[1].Id}));
        RestContext.response = new RestResponse();
        Integer updated = ProbeStatusCountEndpoint.updateStatus();
        Integer persisted = 0;
        for (Account record : [SELECT Description FROM Account WHERE Id IN :ids]) {
            if (record.Description == 'Updated') {
                persisted++;
            }
        }
        System.assertEquals(2, updated);
        System.assertEquals(2, persisted);
        System.debug('COUNT_ROW|' + updated + '|' + persisted + '|END');
    }
}
