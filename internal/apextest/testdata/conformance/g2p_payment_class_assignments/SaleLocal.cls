@IsTest
private class CLASS {
    static void inspect() {
        commercepayments.SaleResponse concrete = new commercepayments.SaleResponse();
        commercepayments.GatewayResponse gateway = concrete;
        System.assert(gateway === concrete, 'response identity');
        System.assert(gateway !== new commercepayments.SaleResponse(), 'distinct response');
    }
    @IsTest static void probe() { inspect(); }
}
