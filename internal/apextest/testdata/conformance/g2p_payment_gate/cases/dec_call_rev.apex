void observe(commercepayments.AuthorizationReversalRequest request) { System.assert(request != null); }
Decimal amount = 2.75;
observe(new commercepayments.AuthorizationReversalRequest(amount, 'synthetic'));
