Object sale = new CommercePayments.SaleResponse();
Object reversal = new CommercePayments.AuthorizationReversalResponse();
Object capture = new CommercePayments.CaptureResponse();
System.assertEquals(new List<Boolean>{true, true, true}, new List<Boolean>{
    sale instanceof CommercePayments.GatewayResponse,
    reversal instanceof CommercePayments.GatewayResponse,
    capture instanceof CommercePayments.GatewayResponse
});
