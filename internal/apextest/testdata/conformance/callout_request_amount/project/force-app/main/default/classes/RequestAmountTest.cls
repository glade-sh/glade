@IsTest
private class RequestAmountTest {
    private static final String PROBE_ENDPOINT = 'https://request.example.invalid/mock';
    private static Integer sends = 0;

    private class RequestMock implements HttpCalloutMock {
        public HttpResponse respond(HttpRequest req) {
            sends++;
            System.assertEquals(PROBE_ENDPOINT, req.getEndpoint());
            System.assertEquals('POST', req.getMethod());
            System.assertEquals('{"amount":"12.34"}', req.getBody());
            HttpResponse response = new HttpResponse();
            response.setStatusCode(200);
            return response;
        }
    }

    private static HttpRequest buildRequest(String probeEndpoint, Decimal amount) {
        HttpRequest req = new HttpRequest();
        req.setEndpoint(probeEndpoint);
        req.setMethod('POST');
        req.setBody(JSON.serialize(new Map<String, Object>{
            'amount' => String.valueOf(amount.setScale(2))
        }));
        System.assertNotEquals(null, req.getBody());
        return req;
    }

    private static void exercise(String source, Decimal storedAmount) {
        insert new RequestSettings__c(
            SetupOwnerId = UserInfo.getOrganizationId(),
            Endpoint__c = PROBE_ENDPOINT,
            AmountField__c = 'Amount__c'
        );
        RequestTransaction__c txn = new RequestTransaction__c(Name = 'Probe', Amount__c = storedAmount);
        insert txn;

        RequestSettings__c settings = RequestSettings__c.getOrgDefaults();
        System.assertNotEquals(null, settings);
        RequestTransaction__c queried = [SELECT Amount__c FROM RequestTransaction__c WHERE Id = :txn.Id];
        Decimal fieldAmount = (Decimal) queried.get(settings.AmountField__c);
        Decimal amount = source == 'literal' ? 12.34 : fieldAmount;
        System.debug('REQUEST_INPUT|' + source + '|' + settings.Endpoint__c + '|' +
            settings.AmountField__c + '|' + fieldAmount + '|' + amount);
        System.assertEquals(PROBE_ENDPOINT, settings.Endpoint__c);
        System.assertEquals('Amount__c', settings.AmountField__c);
        System.assertEquals(storedAmount, fieldAmount);

        Test.setMock(HttpCalloutMock.class, new RequestMock());
        Test.startTest();
        if (source == 'unset') {
            try {
                buildRequest(settings.Endpoint__c, amount);
                System.assert(false, 'Unset amount reached the end of buildRequest');
            } catch (NullPointerException e) {
                System.assertEquals('System.NullPointerException', e.getTypeName());
                System.assertEquals('Attempt to de-reference a null object', e.getMessage());
                System.debug('REQUEST_RESULT|unset|' + e.getTypeName() + '|' + e.getMessage() + '|' + sends);
            }
            System.assertEquals(0, sends);
        } else {
            HttpRequest req = buildRequest(settings.Endpoint__c, amount);
            System.assertEquals(200, new Http().send(req).getStatusCode());
            System.assertEquals(1, sends);
            System.debug('REQUEST_RESULT|' + source + '|' + req.getBody() + '|' + sends);
        }
        Test.stopTest();
    }

    @IsTest static void literalAmount() {
        exercise('literal', 12.34);
    }

    @IsTest static void queriedAmount() {
        exercise('queried', 12.34);
    }

    @IsTest static void unsetAmount() {
        exercise('unset', null);
    }
}
