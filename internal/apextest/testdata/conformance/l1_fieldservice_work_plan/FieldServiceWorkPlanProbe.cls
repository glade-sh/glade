@IsTest
private class FieldServiceWorkPlanProbe {

    @IsTest static void workOrderMustMatchParent() {
        WorkOrder parent = new WorkOrder(Subject='Parent order');
        WorkOrder other = new WorkOrder(Subject='Other order');
        insert new List<WorkOrder>{parent, other};
        WorkPlan plan = new WorkPlan(Name='Plan', WorkOrderId=other.Id);
        plan.put('ParentRecordId', parent.Id);
        observe(Database.insert(plan, false));
    }

    @IsTest static void missingParent() {
        WorkOrder orderRecord = new WorkOrder(Subject='Parent work order');
        insert orderRecord;
        observe(Database.insert(new WorkPlan(Name='Plan', WorkOrderId=orderRecord.Id), false));
    }

    @IsTest static void missingParentWithLine() {
        WorkOrder orderRecord = new WorkOrder(Subject='Parent work order');
        insert orderRecord;
        WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId=orderRecord.Id);
        insert line;
        observe(Database.insert(new WorkPlan(Name='Plan', WorkOrderLineItemId=line.Id), false));
    }

    @IsTest static void lineOnOrderParent() {
        WorkOrder orderRecord = new WorkOrder(Subject='Parent work order');
        insert orderRecord;
        WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId=orderRecord.Id);
        insert line;
        WorkPlan plan = new WorkPlan(Name='Plan', WorkOrderLineItemId=line.Id);
        plan.put('ParentRecordId', orderRecord.Id);
        observe(Database.insert(plan, false));
    }

    @IsTest static void lineOnLineParent() {
        WorkOrder orderRecord = new WorkOrder(Subject='Parent work order');
        insert orderRecord;
        WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId=orderRecord.Id);
        insert line;
        WorkPlan plan = new WorkPlan(Name='Plan', WorkOrderId=orderRecord.Id, WorkOrderLineItemId=line.Id);
        plan.put('ParentRecordId', line.Id);
        insert plan;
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
