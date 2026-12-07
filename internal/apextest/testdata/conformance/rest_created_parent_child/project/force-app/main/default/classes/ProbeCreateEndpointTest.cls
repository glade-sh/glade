@IsTest
private class ProbeCreateEndpointTest {
    private static void verifyRows() {
        Account a = [SELECT Id FROM Account WHERE Name = 'Parent row'];
        Integer children = [SELECT COUNT() FROM Contact
                            WHERE AccountId = :a.Id AND LastName = 'Child row'];
        System.debug(children);
        System.assertEquals(1, children);
    }

    @IsTest
    static void directHandler() {
        RestContext.request = new RestRequest();
        RestContext.request.requestBody = Blob.valueOf('{"name":"Parent row"}');
        RestContext.response = new RestResponse();
        ProbeCreateEndpoint.createRows();
        System.debug(RestContext.response.statusCode);
        System.assertEquals(201, RestContext.response.statusCode);
        verifyRows();
    }

    @IsTest
    static void directDml() {
        Account a = new Account(Name = 'Parent row');
        insert a;
        insert new Contact(LastName = 'Child row', AccountId = a.Id);
        verifyRows();
    }
}
