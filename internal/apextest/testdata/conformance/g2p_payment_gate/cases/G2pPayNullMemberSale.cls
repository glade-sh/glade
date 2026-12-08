@IsTest private class G2pPayNullMemberSale {
    @IsTest static void probe() {
        commercepayments.SaleRequest request = null;
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.Sale);
        Object observed = holder.getPaymentRequest();
        System.assertEquals(false, observed instanceof commercepayments.PaymentGatewayRequest);
    }
}
