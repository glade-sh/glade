@IsTest
private class FieldServiceMaintenanceProbe {
    @IsTest static void ruleCannotHaveTwoParents() {
        MaintenancePlan plan = makePlan();
        MaintenanceAsset item = makeAsset(plan);
        observe(Database.insert(new MaintenanceWorkRule(Title='Calendar rule',
            SortOrder=1, ParentMaintenancePlanId=plan.Id, ParentMaintenanceRecordId=item.Id,
            Type='Calendar', RecurrencePattern='FREQ=DAILY;INTERVAL=1'), false));
    }

    @IsTest static void ruleMustHaveParent() {
        observe(Database.insert(new MaintenanceWorkRule(Title='Calendar rule',
            SortOrder=1, Type='Calendar', RecurrencePattern='FREQ=DAILY;INTERVAL=1'), false));
    }

    @IsTest static void calendarRuleCannotHaveFilter() {
        MaintenancePlan plan = makePlan();
        MaintenanceAsset item = makeAsset(plan);
        RecordsetFilterCriteria filter = makeFilter();
        observe(Database.insert(new MaintenanceWorkRule(Title='Calendar rule',
            SortOrder=1, ParentMaintenanceRecordId=item.Id, Type='Calendar',
            RecurrencePattern='FREQ=DAILY;INTERVAL=1', RecordsetFilterCriteriaId=filter.Id), false));
    }

    @IsTest static void criteriaFilterRequiresAssetParent() {
        MaintenancePlan plan = makePlan();
        RecordsetFilterCriteria filter = makeFilter();
        observe(Database.insert(new MaintenanceWorkRule(Title='Criteria rule', SortOrder=1,
            Type='CriteriaValue', ParentMaintenancePlanId=plan.Id, RecordsetFilterCriteriaId=filter.Id), false));
    }

    @IsTest static void criteriaFilterAllowsAssetParent() {
        MaintenancePlan plan = makePlan();
        MaintenanceAsset item = makeAsset(plan);
        RecordsetFilterCriteria filter = makeFilter();
        insert new MaintenanceWorkRule(Title='Criteria rule', SortOrder=1,
            Type='CriteriaValue', ParentMaintenanceRecordId=item.Id, RecordsetFilterCriteriaId=filter.Id);
    }

    private static RecordsetFilterCriteria makeFilter() {
        RecordsetFilterCriteria filter = new RecordsetFilterCriteria(
            Name='Asset filter', SourceObject='MaintenanceWorkRule', FilteredObject='Asset');
        insert as system filter;
        insert as system new RecordsetFilterCriteriaRule(RecordsetFilterCriteriaId=filter.Id,
            Index=1, CriteriaField='Asset.Status', Value='Installed');
        filter.IsActive = true;
        update as system filter;
        return filter;
    }

    private static MaintenanceAsset makeAsset(MaintenancePlan plan) {
        Account customer = new Account(Name='Customer');
        insert customer;
        Asset equipment = new Asset(Name='Equipment', AccountId=customer.Id);
        insert equipment;
        MaintenanceAsset item = new MaintenanceAsset(MaintenancePlanId=plan.Id, AssetId=equipment.Id);
        insert item;
        return item;
    }

    @IsTest static void calendarRuleNeedsRecurrence() {
        MaintenancePlan plan = makePlan();
        observe(Database.insert(new MaintenanceWorkRule(Title='Calendar rule',
            SortOrder=1, ParentMaintenancePlanId=plan.Id, Type='Calendar-based'), false));
    }

    @IsTest static void criteriaRuleNeedsFilter() {
        MaintenancePlan plan = makePlan();
        MaintenanceAsset item = makeAsset(plan);
        observe(Database.insert(new MaintenanceWorkRule(Title='Criteria rule',
            SortOrder=1, ParentMaintenanceRecordId=item.Id, Type='Criteria-based'), false));
    }

    @IsTest static void calendarApiValueNeedsRecurrence() {
        MaintenancePlan plan = makePlan();
        observe(Database.insert(new MaintenanceWorkRule(Title='Calendar rule',
            SortOrder=1, ParentMaintenancePlanId=plan.Id, Type='Calendar'), false));
    }

    @IsTest static void criteriaApiValueNeedsFilter() {
        MaintenancePlan plan = makePlan();
        MaintenanceAsset item = makeAsset(plan);
        observe(Database.insert(new MaintenanceWorkRule(Title='Criteria rule',
            SortOrder=1, ParentMaintenanceRecordId=item.Id, Type='CriteriaValue'), false));
    }

    private static MaintenancePlan makePlan() {
        Date start = Date.today().addDays(1);
        MaintenancePlan plan = new MaintenancePlan(MaintenancePlanTitle='Plan',
            StartDate=start, NextSuggestedMaintenanceDate=start, GenerationTimeframe=1,
            GenerationTimeframeType='Months');
        insert plan;
        return plan;
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }

    @IsTest static void rejectDisplayLabelOnUpdate() {
        MaintenancePlan plan=makePlan();
        MaintenanceWorkRule record = new MaintenanceWorkRule(Title='Calendar rule',SortOrder=1,
            ParentMaintenancePlanId=plan.Id,Type='Calendar',RecurrencePattern='FREQ=DAILY;INTERVAL=1');
        insert record;
        record.Type='Calendar-based';
        observe(Database.update(record,false));
    }
}
