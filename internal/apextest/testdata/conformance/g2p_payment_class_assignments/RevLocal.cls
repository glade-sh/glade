@IsTest
private class CLASS {
    static void inspect() {
        commercepayments.AuthorizationReversalResponse concrete = new commercepayments.AuthorizationReversalResponse();
        commercepayments.GatewayResponse gateway = concrete;
        System.assert(gateway === concrete, 'response identity');
        System.assert(gateway !== new commercepayments.AuthorizationReversalResponse(), 'distinct response');
    }
    @IsTest static void probe() { inspect(); }
}
