@IsTest private class G2pPayReqMemberSale {
    @IsTest static void probe() {
        commercepayments.SaleRequest request = new commercepayments.SaleRequest(7);
        commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.Sale);
        Object observed = holder.getPaymentRequest();
        System.assert(observed instanceof commercepayments.PaymentGatewayRequest);
    }
}
