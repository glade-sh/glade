Object request = new CommercePayments.PaymentMethodTokenizationRequest();
Object response = new CommercePayments.PaymentMethodTokenizationResponse();
System.assertEquals(new List<Boolean>{false, false}, new List<Boolean>{
    request instanceof PaymentGatewayRequest,
    response instanceof GatewayResponse
}, 'project interface checks');
