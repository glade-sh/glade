@IsTest private class G2pPayDirectReqMemberRev {
    @IsTest static void probe() {
        Double amount = 7.25; String ref = 'ref';
        commercepayments.AuthorizationReversalRequest req = new commercepayments.AuthorizationReversalRequest(amount, ref);
        commercepayments.PaymentGatewayContext ctx = new commercepayments.PaymentGatewayContext(req, commercepayments.RequestType.AuthorizationReversal);
        System.assert(ctx.getPaymentRequest() instanceof commercepayments.PaymentGatewayRequest);
    }
}
