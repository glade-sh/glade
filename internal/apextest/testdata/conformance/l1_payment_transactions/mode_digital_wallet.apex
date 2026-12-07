Database.SaveResult outcome = Database.insert(new DigitalWallet(
    Status = 'Active', ProcessingMode = 'Salesforce'
), false);
System.assert(Database.insert(new DigitalWallet(
    Status = 'Active', ProcessingMode = 'External'
), false).isSuccess());
