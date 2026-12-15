@IsTest
private class CLASS {
    private class Target {
        public commercepayments.PaymentGatewayContext slot { get; set; }
    }
    @IsTest static void probe() {
        Target holder = new Target();
        commercepayments.SaleRequest sample = new commercepayments.SaleRequest(4);
        holder.slot = new commercepayments.PaymentGatewayContext(sample, commercepayments.RequestType.Sale);
        System.assert(holder.slot.getPaymentRequest() === sample, 'request identity');
        System.assertEquals(commercepayments.RequestType.Sale, holder.slot.getPaymentRequestType());
    }
}
