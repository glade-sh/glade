@IsTest private class G2pPayLegacyCtxRevLegacy {
    static testMethod void probe() {
        commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest(7, 'synthetic');
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.AuthorizationReversal);
        System.assert(holder.getPaymentRequest() === request);
    }
}
