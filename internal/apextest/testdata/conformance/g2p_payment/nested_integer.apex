Integer units = 4;
Double fraction = (Double)1.5;
Decimal money = 1.5;
commercepayments.PaymentGatewayContext context = new commercepayments.PaymentGatewayContext(new commercepayments.AuthorizationRequest(units), commercepayments.RequestType.Authorize);
