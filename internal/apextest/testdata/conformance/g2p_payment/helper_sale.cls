@IsTest private class CLASS {
    static void verifyIdentity() {
        commercepayments.SaleResponse local = new commercepayments.SaleResponse();
        commercepayments.GatewayResponse gateway = local;
        System.assert(gateway === local, 'response identity');
    }
    @IsTest static void probe() { verifyIdentity(); }
}
