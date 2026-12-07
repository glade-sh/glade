public class WorkPlanConflictProbe {
    public static String observe() {
        WorkOrder parent = new WorkOrder(Subject = 'Parent');
        WorkOrder other = new WorkOrder(Subject = 'Other');
        insert new List<WorkOrder>{parent, other};
        List<WorkPlan> plans = new List<WorkPlan>{
            new WorkPlan(Name = 'Same', ParentRecordId = parent.Id, WorkOrderId = parent.Id),
            new WorkPlan(Name = 'Different', ParentRecordId = parent.Id, WorkOrderId = other.Id)
        };
        List<Database.SaveResult> results = Database.insert(plans, false);
        String out = 'same=' + results[0].isSuccess() + '|different=' + results[1].isSuccess();
        for (Database.Error failure : results[1].getErrors()) {
            out += '|error=' + failure.getStatusCode() + ':' + failure.getMessage() + ':' + failure.getFields();
        }
        return out;
    }
}
