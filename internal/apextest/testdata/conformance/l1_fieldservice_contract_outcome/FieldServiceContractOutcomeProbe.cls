@IsTest
private class FieldServiceContractOutcomeProbe {
    @IsTest static void outcomeRejectsIneligibleFilter() {
        ContractLineOutcome outcome = makeOutcome();
        RecordsetFilterCriteria filter = makeFilter('MaintenanceWorkRule', 'Asset.Status', 'Installed');
        outcome.put('RecordsetFilterCriteriaId', filter.Id);
        observe(Database.insert(outcome, false));
    }

    @IsTest static void outcomeCannotClearFilter() {
        ContractLineOutcome outcome = makeOutcome();
        RecordsetFilterCriteria filter = makeFilter('ContractLineOutcome', 'Asset.Quantity', '1');
        outcome.put('RecordsetFilterCriteriaId', filter.Id);
        insert outcome;
        outcome.put('RecordsetFilterCriteriaId', null);
        observe(Database.update(outcome, false));
    }

    private static RecordsetFilterCriteria makeFilter(String source, String criteriaField, String criteriaValue) {
        RecordsetFilterCriteria filter = new RecordsetFilterCriteria(
            Name='Asset filter', SourceObject=source, FilteredObject='Asset');
        insert as system filter;
        insert as system new RecordsetFilterCriteriaRule(RecordsetFilterCriteriaId=filter.Id,
            Index=1, CriteriaField=criteriaField, Value=criteriaValue);
        filter.IsActive = true;
        update as system filter;
        return filter;
    }

    @IsTest static void outcomeRequiresFilter() {
        observe(Database.insert(makeOutcome(), false));
    }

    @IsTest static void parentAssetIsRequiredBeforeFilter() {
        Database.SaveResult result = Database.insert(makeOutcome(false), false);
        if (result.isSuccess()) return;
        System.assertEquals(2, result.getErrors().size());
        Database.Error filterError = result.getErrors()[1];
        System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, filterError.getStatusCode());
        System.assertEquals(new List<String>{'RecordsetFilterCriteriaId'}, filterError.getFields());
        Database.Error first = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(first.getStatusCode()), first.getMessage(), String.join(first.getFields(), ',')
        }));
    }

    @IsTest static void parentAssetAndDatesAreRequiredBeforeFilter() {
        ContractLineOutcome outcome = makeOutcome(false, false);
        List<String> listError;
        try {
            insert as system new List<ContractLineOutcome>{outcome, outcome.clone(), outcome.clone()};
        } catch (DmlException error) {
            System.assertEquals(0, error.getDmlIndex(0));
            listError = new List<String>{String.valueOf(error.getDmlType(0)), error.getDmlMessage(0),
                String.join(error.getDmlFieldNames(0), ',')};
        }

        Database.SaveResult result = Database.insert(outcome, false);
        if (result.isSuccess()) return;
        System.assertEquals(2, result.getErrors().size());
        Database.Error filterError = result.getErrors()[1];
        System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, filterError.getStatusCode());
        System.assertEquals(new List<String>{'RecordsetFilterCriteriaId'}, filterError.getFields());
        Database.Error parentError = result.getErrors()[0];
        List<String> partialError = new List<String>{String.valueOf(parentError.getStatusCode()),
            parentError.getMessage(), String.join(parentError.getFields(), ',')};
        System.assertEquals(listError, partialError);
        System.assert(false, 'DML|' + JSON.serialize(partialError));
    }

    private static ContractLineOutcome makeOutcome() {
        return makeOutcome(true);
    }

    private static ContractLineOutcome makeOutcome(Boolean hasAsset) {
        return makeOutcome(hasAsset, true);
    }

    private static ContractLineOutcome makeOutcome(Boolean hasAsset, Boolean hasDates) {
        Account customer = new Account(Name='Contract customer');
        insert customer;
        Asset equipment = new Asset(Name='Covered equipment', AccountId=customer.Id);
        insert equipment;
        Product2 product = new Product2(Name='Service product', IsActive=true);
        insert product;
        Id book = Test.getStandardPricebookId();
        PricebookEntry entry = new PricebookEntry(Pricebook2Id=book, Product2Id=product.Id,
            UnitPrice=1, IsActive=true);
        insert entry;
        Date dateStart = Date.today();
        Date dateEnd = dateStart.addDays(30);
        ServiceContract agreement = new ServiceContract(Name='Service agreement',
            AccountId=customer.Id, Pricebook2Id=book);
        insert agreement;
        ContractLineItem line = new ContractLineItem(ServiceContractId=agreement.Id,
            PricebookEntryId=entry.Id, Quantity=1, UnitPrice=1, AssetId=hasAsset ? equipment.Id : null,
            StartDate=hasDates ? dateStart : null, EndDate=hasDates ? dateEnd : null);
        insert line;
        Datetime start = Datetime.newInstance(dateStart, Time.newInstance(0, 0, 0, 0));
        return new ContractLineOutcome(Name='Measured outcome',
            ContractLineItemId=line.Id, StartDate=start, EndDate=start.addDays(29),
            CaptureFrequency='Daily', CalculationMethod='Average');
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }
}
