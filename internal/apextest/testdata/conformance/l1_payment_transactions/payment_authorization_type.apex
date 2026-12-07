PaymentAuthorization authorization = new PaymentAuthorization(Amount = 10, Status = 'Draft', ProcessingMode = 'External');
insert authorization;
Database.SaveResult outcome = Database.insert(new Payment(
    Amount = 10, Status = 'Draft', Type = 'Sale', ProcessingMode = 'External', PaymentAuthorizationId = authorization.Id
), false);
System.assert(Database.insert(new Payment(
    Amount = 10, Status = 'Draft', Type = 'Capture', ProcessingMode = 'External', PaymentAuthorizationId = authorization.Id
), false).isSuccess());
