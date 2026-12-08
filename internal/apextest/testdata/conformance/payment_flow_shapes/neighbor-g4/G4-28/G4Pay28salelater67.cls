@IsTest
private class G4Pay28salelater67 {

    @IsTest static void probe() {
        commercepayments.SaleRequest sample = new commercepayments.SaleRequest(3);
        commercepayments.PaymentGatewayContext context;
        context = new commercepayments.PaymentGatewayContext(sample, commercepayments.RequestType.Sale);
        System.assert(false, 'G4:' + (context.getPaymentRequest() === sample));
    }
}
