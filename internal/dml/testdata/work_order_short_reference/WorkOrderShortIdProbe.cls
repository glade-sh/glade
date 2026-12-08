public class WorkOrderShortIdProbe {
    public static String observe() {
        WorkOrder parent = new WorkOrder(Subject='Parent');
        WorkOrder other = new WorkOrder(Subject='Other');
        insert new List<WorkOrder>{parent, other};
        String full = String.valueOf(parent.Id);
        String shortId = full.left(15);
        Id ref = Id.valueOf(shortId);
        String alternate = shortId + (full.endsWith('AAA') ? 'AAB' : 'AAA');
        Database.SaveResult seeded = Database.insert(new WorkOrder(Id=alternate, Subject='Collision'), false);
        Id missing = Id.valueOf(shortId.left(9) + 'ZZZZZZ');
        Integer existing = [SELECT count() FROM WorkOrder WHERE Id=:missing];
        List<Database.SaveResult> plans = Database.insert(new List<WorkPlan>{
            new WorkPlan(Name='Same', ParentRecordId=parent.Id, WorkOrderId=ref),
            new WorkPlan(Name='Different', ParentRecordId=other.Id, WorkOrderId=ref),
            new WorkPlan(Name='Missing work order', ParentRecordId=parent.Id, WorkOrderId=missing),
            new WorkPlan(Name='Missing parent', ParentRecordId=missing, WorkOrderId=parent.Id)
        }, false);
        Id savedId = plans[0].getId();
        WorkPlan saved = [SELECT WorkOrderId FROM WorkPlan WHERE Id=:savedId];
        return 'expanded=' + String.valueOf(ref).equals(full) +
            '|seed=' + seeded.getErrors()[0].getStatusCode() +
            '|matches=' + (saved.WorkOrderId == parent.Id) +
            '|different=' + plans[1].getErrors()[0].getStatusCode() +
            '|absent=' + (existing == 0) + '|missingOrder=' + plans[2].getErrors()[0].getStatusCode() +
            '|missingParent=' + plans[3].getErrors()[0].getStatusCode();
    }
}
