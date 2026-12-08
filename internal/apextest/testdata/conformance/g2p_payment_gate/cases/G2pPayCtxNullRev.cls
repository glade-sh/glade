@IsTest private class G2pPayCtxNullRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request = null;
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.AuthorizationReversal);
        System.assertEquals(null, holder.getPaymentRequest());
    }
}
