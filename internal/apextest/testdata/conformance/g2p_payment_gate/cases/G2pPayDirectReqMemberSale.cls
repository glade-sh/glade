@IsTest private class G2pPayDirectReqMemberSale {
    @IsTest static void probe() {
        Double amount = 7.25; String ref = 'ref';
        commercepayments.SaleRequest req = new commercepayments.SaleRequest(amount);
        commercepayments.PaymentGatewayContext ctx = new commercepayments.PaymentGatewayContext(req, commercepayments.RequestType.Sale);
        System.assert(ctx.getPaymentRequest() instanceof commercepayments.PaymentGatewayRequest);
    }
}
