@IsTest
private class ContractLineOutcomeMissingAssetProbe {
    @IsTest static void probe() {
        Account customer = new Account(Name = 'Synthetic Account');
        insert as system customer;
        Id pricebookId = Test.getStandardPricebookId();
        Product2 product = new Product2(Name = 'Synthetic Product', IsActive = true);
        insert as system product;
        PricebookEntry entry = new PricebookEntry(
            Pricebook2Id = pricebookId, Product2Id = product.Id, UnitPrice = 1, IsActive = true);
        insert as system entry;
        ServiceContract contract = new ServiceContract(
            Name = 'Synthetic Contract', AccountId = customer.Id, Pricebook2Id = pricebookId);
        insert as system contract;
        ContractLineItem line = new ContractLineItem(
            ServiceContractId = contract.Id, PricebookEntryId = entry.Id, Quantity = 1, UnitPrice = 1,
            StartDate = Date.today(), EndDate = Date.today().addDays(30));
        insert as system line;

        ContractLineOutcome outcome = new ContractLineOutcome(
            ContractLineItemId = line.Id, RecordsetFilterCriteriaId = null, Name = 'Synthetic Outcome',
            CalculationMethod = 'Average', CaptureFrequency = 'Daily',
            StartDate = System.now(), EndDate = System.now().addDays(1));
        String observation = 'OK';
        try {
            insert as system outcome;
        } catch (DmlException e) {
            observation = 'EXC ' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'CAPTURE|' + observation);
    }
}
