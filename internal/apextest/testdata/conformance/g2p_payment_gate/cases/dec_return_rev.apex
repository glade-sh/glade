commercepayments.AuthorizationReversalRequest makeRequest(Decimal amount) { return new commercepayments.AuthorizationReversalRequest(amount, 'synthetic'); }
System.assert(makeRequest(2.75) != null);
