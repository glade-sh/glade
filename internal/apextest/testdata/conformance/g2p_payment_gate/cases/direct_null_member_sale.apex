commercepayments.SaleRequest req = null;
commercepayments.PaymentGatewayContext ctx = new commercepayments.PaymentGatewayContext(req, commercepayments.RequestType.Sale);
System.assertEquals(false, ctx.getPaymentRequest() instanceof commercepayments.PaymentGatewayRequest);
