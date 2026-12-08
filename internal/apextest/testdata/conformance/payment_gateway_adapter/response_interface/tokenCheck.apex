Object request = new CommercePayments.PaymentMethodTokenizationRequest();
Object response = new CommercePayments.PaymentMethodTokenizationResponse();
System.assertEquals(new List<Boolean>{true, true}, new List<Boolean>{
    request instanceof CommercePayments.PaymentGatewayRequest,
    response instanceof CommercePayments.GatewayResponse
}, 'platform interface checks');
