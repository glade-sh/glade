@IsTest private class CLASS {
    static commercepayments.PaymentGatewayContext held { get; set; }
    @IsTest static void probe() {
        commercepayments.SaleRequest request = new commercepayments.SaleRequest(3);
        held = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.Sale);
        System.assert(held.getPaymentRequest() === request, 'request identity');
    }
}
