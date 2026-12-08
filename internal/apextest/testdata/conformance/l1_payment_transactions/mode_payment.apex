Database.SaveResult outcome = Database.insert(new Payment(
    Amount = 10, Status = 'Draft', Type = 'Sale', ProcessingMode = 'Salesforce'
), false);
System.assert(Database.insert(new Payment(
    Amount = 10, Status = 'Draft', Type = 'Sale', ProcessingMode = 'External'
), false).isSuccess());
