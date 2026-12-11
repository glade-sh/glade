@IsTest
private class CLASS {
    private class Target {
        public commercepayments.PaymentGatewayContext slot { get; set; }
    }
    @IsTest static void probe() {
        Target holder = new Target();
        commercepayments.AuthorizationReversalRequest sample = new commercepayments.AuthorizationReversalRequest(4, 'g2-synthetic-ref');
        holder.slot = new commercepayments.PaymentGatewayContext(sample, commercepayments.RequestType.AuthorizationReversal);
        System.assert(holder.slot.getPaymentRequest() === sample, 'request identity');
        System.assertEquals(commercepayments.RequestType.AuthorizationReversal, holder.slot.getPaymentRequestType());
    }
}
