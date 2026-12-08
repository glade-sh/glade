CommercePayments.PaymentGatewayAdapter saleAdapter = new GatewayResponseProbeAdapter('sale');
Object sale = saleAdapter.processRequest(null);
System.assert(sale instanceof CommercePayments.SaleResponse, 'returned Sale concrete type');

CommercePayments.PaymentGatewayAdapter reversalAdapter = new GatewayResponseProbeAdapter('reversal');
Object reversal = reversalAdapter.processRequest(null);
System.assert(reversal instanceof CommercePayments.AuthorizationReversalResponse, 'returned AuthorizationReversal concrete type');

CommercePayments.PaymentGatewayAdapter captureAdapter = new GatewayResponseProbeAdapter('capture');
Object capture = captureAdapter.processRequest(null);
System.assert(capture instanceof CommercePayments.CaptureResponse, 'returned Capture concrete type');

System.assertEquals(new List<Boolean>{true, true, true}, new List<Boolean>{
    sale instanceof CommercePayments.GatewayResponse,
    reversal instanceof CommercePayments.GatewayResponse,
    capture instanceof CommercePayments.GatewayResponse
});
