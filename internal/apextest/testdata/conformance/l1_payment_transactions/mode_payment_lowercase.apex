Database.SaveResult outcome = Database.insert(new Payment(
    Amount = 10, Status = 'Draft', Type = 'Sale', ProcessingMode = 'salesforce'
), false);
