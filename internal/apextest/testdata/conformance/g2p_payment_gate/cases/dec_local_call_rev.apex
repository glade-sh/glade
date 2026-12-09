void observe(commercepayments.AuthorizationReversalRequest request) { System.assert(request != null); }
void callRequest(Decimal amount) { observe(new commercepayments.AuthorizationReversalRequest(amount, 'synthetic')); }
callRequest(2.75);
