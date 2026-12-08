void observe(commercepayments.SaleRequest request) { System.assert(request != null); }
void callRequest(Decimal amount) { observe(new commercepayments.SaleRequest(amount)); }
callRequest(2.75);
