void checkResponse(commercepayments.SaleResponse original) { commercepayments.GatewayResponse response = original;
System.assert(response === original); }
checkResponse(new commercepayments.SaleResponse());
