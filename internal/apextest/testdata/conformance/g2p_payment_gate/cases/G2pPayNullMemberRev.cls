@IsTest private class G2pPayNullMemberRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request = null;
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.AuthorizationReversal);
        Object observed = holder.getPaymentRequest();
        System.assertEquals(false, observed instanceof commercepayments.PaymentGatewayRequest);
    }
}
