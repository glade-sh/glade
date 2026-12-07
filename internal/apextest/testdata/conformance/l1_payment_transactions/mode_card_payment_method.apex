Database.SaveResult outcome = Database.insert(new CardPaymentMethod(
    Status = 'Active', ProcessingMode = 'Salesforce'
), false);
System.assert(Database.insert(new CardPaymentMethod(
    Status = 'Active', ProcessingMode = 'External'
), false).isSuccess());
