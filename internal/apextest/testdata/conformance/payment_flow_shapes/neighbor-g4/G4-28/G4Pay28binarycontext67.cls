@IsTest private class G4Pay28binarycontext67 {
    @IsTest static void probe() {
        commercepayments.SaleRequest req = new commercepayments.SaleRequest(1 + 2);
        commercepayments.PaymentGatewayContext ctx = new commercepayments.PaymentGatewayContext(req, commercepayments.RequestType.Sale);
        System.assert(false, 'G4:' + (ctx.getPaymentRequest() === req));
    }
}
