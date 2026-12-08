@IsTest private class G2pPayCtxLaterSale {
    @IsTest static void probe() {
        commercepayments.SaleRequest request;
        request = new commercepayments.SaleRequest(7);
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.Sale);
        System.assert(holder.getPaymentRequest() === request);
    }
}
