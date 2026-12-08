Database.SaveResult outcome = Database.insert(new Refund(
    Amount = 10, Status = 'Draft', Type = 'Referenced', ProcessingMode = 'Salesforce'
), false);
System.assert(Database.insert(new Refund(
    Amount = 10, Status = 'Draft', Type = 'Referenced', ProcessingMode = 'External'
), false).isSuccess());
