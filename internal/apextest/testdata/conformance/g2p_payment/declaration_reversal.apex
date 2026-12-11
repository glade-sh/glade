Integer units = 4;
Double fraction = (Double)1.5;
Decimal money = 1.5;
commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest(units - 1, 'pay-' + String.valueOf(units));
