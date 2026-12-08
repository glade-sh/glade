@IsTest private class G2pPayLegacyCtxSaleLegacy {
    static testMethod void probe() {
        commercepayments.SaleRequest request = new commercepayments.SaleRequest(7);
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.Sale);
        System.assert(holder.getPaymentRequest() === request);
    }
}
