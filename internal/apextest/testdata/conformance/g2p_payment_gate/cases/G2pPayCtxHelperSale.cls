@IsTest private class G2pPayCtxHelperSale {
    static commercepayments.SaleRequest makeRequest() { return new commercepayments.SaleRequest(7); }
    @IsTest static void probe() {
        commercepayments.SaleRequest request = makeRequest();
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.Sale);
        System.assert(holder.getPaymentRequest() === request);
    }
}
