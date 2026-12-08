PaymentAuthorization authorization = new PaymentAuthorization(Amount = 10, Status = 'Draft', ProcessingMode = 'External');
insert authorization;
Database.SaveResult outcome = Database.insert(new PaymentAuthAdjustment(
    Amount = 10, Status = 'Draft', Type = 'Reversal', PaymentAuthorizationId = authorization.Id, ProcessingMode = 'Salesforce'
), false);
System.assert(Database.insert(new PaymentAuthAdjustment(
    Amount = 10, Status = 'Draft', Type = 'Reversal', PaymentAuthorizationId = authorization.Id, ProcessingMode = 'External'
), false).isSuccess());
