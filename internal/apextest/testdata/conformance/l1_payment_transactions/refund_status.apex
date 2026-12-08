Id payment = '0aQ000000000001';
Id draftRefund = '0cb000000000001';
Id processedRefund = '0cb000000000002';
Database.SaveResult outcome = Database.insert(new RefundLinePayment(
    PaymentId = payment, RefundId = draftRefund, Amount = 1, Type = 'Applied', HasBeenUnapplied = 'No'
), false);
System.assert(Database.insert(new RefundLinePayment(
    PaymentId = payment, RefundId = processedRefund, Amount = 1, Type = 'Applied', HasBeenUnapplied = 'No'
), false).isSuccess());
