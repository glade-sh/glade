@IsTest private class CLASS {
    static void verifyIdentity() {
        commercepayments.AuthorizationReversalResponse local = new commercepayments.AuthorizationReversalResponse();
        commercepayments.GatewayResponse gateway = local;
        System.assert(gateway === local, 'response identity');
    }
    @IsTest static void probe() { verifyIdentity(); }
}
