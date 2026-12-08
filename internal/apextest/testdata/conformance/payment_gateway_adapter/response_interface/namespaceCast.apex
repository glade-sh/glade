Object request = new CommercePayments.PaymentMethodTokenizationRequest();
Object response = new CommercePayments.PaymentMethodTokenizationResponse();
Boolean requestRejected = false;
Boolean responseRejected = false;
try {
    PaymentGatewayRequest invalidRequest = (PaymentGatewayRequest) request;
} catch (System.TypeException e) {
    requestRejected = true;
}
try {
    GatewayResponse invalidResponse = (GatewayResponse) response;
} catch (System.TypeException e) {
    responseRejected = true;
}
System.assertEquals(new List<Boolean>{true, true}, new List<Boolean>{
    requestRejected, responseRejected
}, 'project interface casts');
