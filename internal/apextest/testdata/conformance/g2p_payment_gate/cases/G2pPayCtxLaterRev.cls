@IsTest private class G2pPayCtxLaterRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request;
        request = new commercepayments.AuthorizationReversalRequest(7, 'synthetic');
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.AuthorizationReversal);
        System.assert(holder.getPaymentRequest() === request);
    }
}
