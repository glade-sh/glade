@IsTest
private class CLASS {
    @TestSetup static void prepare() {
        commercepayments.AuthorizationReversalResponse concrete = new commercepayments.AuthorizationReversalResponse();
        commercepayments.GatewayResponse gateway = concrete;
        System.assert(gateway === concrete, 'response identity');
        System.assert(gateway !== new commercepayments.AuthorizationReversalResponse(), 'distinct response');
    }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
