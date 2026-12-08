@IsTest private class G2pPayCtxCallSale {
    static commercepayments.SaleRequest supply(commercepayments.SaleRequest value) { return value; }
    @IsTest static void probe() {
        commercepayments.SaleRequest request = new commercepayments.SaleRequest(7);
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(supply(request), commercepayments.RequestType.Sale);
        System.assert(holder.getPaymentRequest() === request);
    }
}
