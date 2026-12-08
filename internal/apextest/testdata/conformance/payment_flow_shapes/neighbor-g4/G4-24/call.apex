void accept(commercepayments.PaymentGatewayContext context) {
    System.debug('G4:completed');
}
accept(new commercepayments.PaymentGatewayContext(new commercepayments.AuthorizationRequest((Double)3.25), commercepayments.RequestType.Authorize));
