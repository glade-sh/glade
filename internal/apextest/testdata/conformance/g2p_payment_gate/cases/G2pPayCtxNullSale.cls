@IsTest private class G2pPayCtxNullSale {
    @IsTest static void probe() {
        commercepayments.SaleRequest request = null;
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.Sale);
        System.assertEquals(null, holder.getPaymentRequest());
    }
}
