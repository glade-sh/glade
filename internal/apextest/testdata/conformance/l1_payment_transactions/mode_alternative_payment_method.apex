Database.SaveResult outcome = Database.insert(new AlternativePaymentMethod(
    Status = 'Active', ProcessingMode = 'Salesforce'
), false);
System.assert(Database.insert(new AlternativePaymentMethod(
    Status = 'Active', ProcessingMode = 'External'
), false).isSuccess());
