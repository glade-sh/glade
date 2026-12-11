WorkOrder parent = new WorkOrder(Subject='Assigned order');
insert parent;
String full = String.valueOf(parent.Id);
String prefix = full.left(15);
String alternate = prefix + (full.endsWith('AAA') ? 'AAB' : 'AAA');
Database.SaveResult seed = Database.insert(new WorkOrder(Id=alternate, Subject='Alternate order'), false);
Database.SaveResult plan = Database.insert(new WorkPlan(Name='Assigned parent', ParentRecordId=Id.valueOf(prefix)), false);
String outcome;
if (plan.isSuccess()) {
    Id planId = plan.getId();
    WorkPlan saved = [SELECT WorkOrderId FROM WorkPlan WHERE Id=:planId];
    outcome = saved.WorkOrderId == null ? 'null' : (saved.WorkOrderId == parent.Id ? 'assigned-parent' : 'other');
} else {
    outcome = 'unsaved/' + plan.getErrors()[0].getStatusCode();
}
r = 'seed=' + (seed.isSuccess() ? 'saved' : String.valueOf(seed.getErrors()[0].getStatusCode())) + '|WorkOrderId=' + outcome;
