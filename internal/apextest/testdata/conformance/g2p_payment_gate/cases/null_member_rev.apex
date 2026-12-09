commercepayments.AuthorizationReversalRequest request = null;
commercepayments.PaymentGatewayContext holder = new commercepayments.PaymentGatewayContext(request, commercepayments.RequestType.AuthorizationReversal);
Object observed = holder.getPaymentRequest();
System.assertEquals(false, observed instanceof commercepayments.PaymentGatewayRequest);
