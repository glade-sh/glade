@IsTest private class G2pPayReqMemberRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest(7, 'synthetic');
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.AuthorizationReversal);
        Object observed = holder.getPaymentRequest();
        System.assert(observed instanceof commercepayments.PaymentGatewayRequest);
    }
}
