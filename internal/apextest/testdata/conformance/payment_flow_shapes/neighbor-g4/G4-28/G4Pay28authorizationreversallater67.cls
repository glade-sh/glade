@IsTest
private class G4Pay28authorizationreversallater67 {

    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest sample = new commercepayments.AuthorizationReversalRequest(3, 'G4 Lark');
        commercepayments.PaymentGatewayContext context;
        context = new commercepayments.PaymentGatewayContext(sample, commercepayments.RequestType.AuthorizationReversal);
        System.assert(false, 'G4:' + (context.getPaymentRequest() === sample));
    }
}
