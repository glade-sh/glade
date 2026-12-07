commercepayments.PaymentGatewayContext context;
context = new commercepayments.PaymentGatewayContext(new commercepayments.AuthorizationRequest((Double)3.25), commercepayments.RequestType.Authorize);
System.debug('G4:completed');
