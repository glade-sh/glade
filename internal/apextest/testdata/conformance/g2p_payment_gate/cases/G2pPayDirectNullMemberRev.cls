@IsTest private class G2pPayDirectNullMemberRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest req = null;
        commercepayments.PaymentGatewayContext ctx = new commercepayments.PaymentGatewayContext(req, commercepayments.RequestType.AuthorizationReversal);
        System.assertEquals(false, ctx.getPaymentRequest() instanceof commercepayments.PaymentGatewayRequest);
    }
}
