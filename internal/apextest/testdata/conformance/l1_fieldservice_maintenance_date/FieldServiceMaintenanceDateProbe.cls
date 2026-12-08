@IsTest
private class FieldServiceMaintenanceDateProbe {
    @IsTest static void workOrderMaintenanceNeedsDate() {
        MaintenancePlan plan = maintenancePlan();
        observe(Database.insert(new WorkOrder(Subject='Scheduled maintenance',
            MaintenancePlanId=plan.Id), false));
    }

    @IsTest static void workOrderLineMaintenanceNeedsDate() {
        MaintenancePlan plan = maintenancePlan();
        WorkOrder orderRecord = new WorkOrder(Subject='Scheduled maintenance');
        insert orderRecord;
        observe(Database.insert(new WorkOrderLineItem(WorkOrderId=orderRecord.Id,
            MaintenancePlanId=plan.Id), false));
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }

    @IsTest static void workOrderMaintenanceWithDate() {
        MaintenancePlan plan = maintenancePlan();
        WorkOrder orderRecord = new WorkOrder(Subject='Scheduled maintenance',
            MaintenancePlanId=plan.Id);
        orderRecord.put('SuggestedMaintenanceDate', Date.today());
        insert orderRecord;
    }

    @IsTest static void workOrderLineMaintenanceWithDate() {
        MaintenancePlan plan = maintenancePlan();
        WorkOrder orderRecord = new WorkOrder(Subject='Scheduled maintenance');
        insert orderRecord;
        WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId=orderRecord.Id,
            MaintenancePlanId=plan.Id);
        line.put('SuggestedMaintenanceDate', Date.today());
        insert line;
    }

    private static MaintenancePlan maintenancePlan() {
        Date start = Date.today().addDays(1);
        MaintenancePlan plan = new MaintenancePlan(MaintenancePlanTitle='Maintenance plan',
            StartDate=start, NextSuggestedMaintenanceDate=start, GenerationTimeframe=1,
            GenerationTimeframeType='Months');
        insert plan;
        return plan;
    }
}
