@IsTest private class CLASS {
    @TestSetup static void verifyIdentity() {
        commercepayments.AuthorizationReversalResponse local = new commercepayments.AuthorizationReversalResponse();
        commercepayments.GatewayResponse gateway = local;
        System.assert(gateway === local, 'response identity');
    }
    @IsTest static void probe() { System.assert(true); }
}
