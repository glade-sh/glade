@IsTest private class G2pPayCtxCallRev {
    static commercepayments.AuthorizationReversalRequest supply(commercepayments.AuthorizationReversalRequest value) { return value; }
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest(7, 'synthetic');
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(supply(request), commercepayments.RequestType.AuthorizationReversal);
        System.assert(holder.getPaymentRequest() === request);
    }
}
