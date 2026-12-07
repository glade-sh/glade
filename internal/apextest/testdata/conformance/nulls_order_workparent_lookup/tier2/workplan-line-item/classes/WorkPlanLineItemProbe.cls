public class WorkPlanLineItemProbe {
    public static String observe() {
        WorkOrder order = new WorkOrder(Subject = 'Parent');
        insert order;
        WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId = order.Id);
        insert line;
        List<WorkPlan> plans = new List<WorkPlan>{
            new WorkPlan(Name = 'With line', ParentRecordId = order.Id, WorkOrderLineItemId = line.Id),
            new WorkPlan(Name = 'No line', ParentRecordId = order.Id, WorkOrderLineItemId = null)
        };
        List<Database.SaveResult> results = Database.insert(plans, false);
        List<WorkPlan> saved = [SELECT WorkOrderId FROM WorkPlan WHERE Id = :results[1].getId()];
        String out = 'line=' + results[0].isSuccess() + '|blank=' + results[1].isSuccess()
            + '|linked=' + (!saved.isEmpty() && saved[0].WorkOrderId == order.Id);
        for (Database.Error failure : results[0].getErrors()) {
            out += '|error=' + failure.getStatusCode() + ':' + failure.getMessage() + ':' + failure.getFields();
        }
        return out;
    }

}
