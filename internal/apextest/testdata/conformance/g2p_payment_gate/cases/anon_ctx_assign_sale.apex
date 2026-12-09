Double amount = 7.25; String ref = 'ref';
commercepayments.SaleRequest req;
req = new commercepayments.SaleRequest(amount);
commercepayments.PaymentGatewayContext ctx = new commercepayments.PaymentGatewayContext(req, commercepayments.RequestType.Sale);
