void checkResponse(commercepayments.AuthorizationReversalResponse original) { commercepayments.GatewayResponse response = original;
System.assert(response === original); }
checkResponse(new commercepayments.AuthorizationReversalResponse());
