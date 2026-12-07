@IsTest
private class ProbeContinuationTest {
    private class ProbeStub {}
    private class ProbeRequest {}
    private class ProbeFuture extends System.WebServiceCalloutFuture {}
    private class ProbeResponse {
        public String value;
        private String[] value_type_info = new String[]{'value', 'urn:probe', 'xsd:string', '0', '1', 'false'};
        private String[] apex_schema_type_info = new String[]{'urn:probe', 'true', 'false'};
        private String[] field_order_type_info = new String[]{'value'};
    }

    private static ProbeFuture beginProbe(Continuation c, String probeEndpoint) {
        ProbeFuture f = (ProbeFuture) WebServiceCallout.beginInvoke(
            new ProbeStub(), new ProbeRequest(), ProbeFuture.class, c,
            new String[]{probeEndpoint, '', 'urn:probe', 'ask', 'urn:probe', 'reply', 'ProbeContinuationTest.ProbeResponse'}
        );
        System.assertNotEquals(null, f);
        System.assertEquals(1, c.getRequests().size());
        return f;
    }

    @IsTest static void missingResponse() {
        Continuation c = new Continuation(1);
        ProbeFuture f = beginProbe(c, 'https://probe.invalid/soap');
        try {
            WebServiceCallout.endInvoke(f);
            System.assert(false, 'Expected endInvoke to throw for the missing response');
        } catch (NullPointerException e) {
            System.assertEquals('Attempt to de-reference a null object', e.getMessage());
        }
    }

    @IsTest static void registeredResponse() {
        Continuation c = new Continuation(1);
        ProbeFuture f = beginProbe(c, 'https://probe.invalid/soap');
        String label = c.getRequests().keySet().iterator().next();
        HttpResponse response = new HttpResponse();
        response.setBody('<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>' +
            '<p:reply xmlns:p="urn:probe"><p:value>fixture reply</p:value></p:reply>' +
            '</s:Body></s:Envelope>');
        Test.setContinuationResponse(label, response);
        ProbeResponse result = (ProbeResponse) WebServiceCallout.endInvoke(f);
        System.assertEquals('fixture reply', result.value);
    }
}
