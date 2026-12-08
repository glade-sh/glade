Database.SaveResult outcome = Database.insert(new PaymentAuthorization(
    Amount = 10, Status = 'Draft', ProcessingMode = 'Salesforce'
), false);
System.assert(Database.insert(new PaymentAuthorization(
    Amount = 10, Status = 'Draft', ProcessingMode = 'External'
), false).isSuccess());
