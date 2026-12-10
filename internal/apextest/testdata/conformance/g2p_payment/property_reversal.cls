@IsTest private class CLASS {
    static commercepayments.PaymentGatewayContext held { get; set; }
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest(3, 'ref');
        held = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.AuthorizationReversal);
        System.assert(held.getPaymentRequest() === request, 'request identity');
    }
}
