@IsTest private class G2pPayCtxHelperRev {
    static commercepayments.AuthorizationReversalRequest makeRequest() { return new commercepayments.AuthorizationReversalRequest(7, 'synthetic'); }
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request = makeRequest();
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.AuthorizationReversal);
        System.assert(holder.getPaymentRequest() === request);
    }
}
