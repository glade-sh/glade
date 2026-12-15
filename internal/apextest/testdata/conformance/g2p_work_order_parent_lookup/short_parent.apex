WorkOrder original = new WorkOrder(Subject='Short reference control');
insert original;
String full = String.valueOf(original.Id);
String prefix = full.left(15);
String suffix = full.endsWith('AAA') ? 'AAB' : 'AAA';
WorkOrder contender = new WorkOrder(Id=prefix + suffix, Subject='Short reference contender');
Database.SaveResult seed = Database.insert(contender, false);
WorkPlan plan = new WorkPlan(Name='Short parent', ParentRecordId=Id.valueOf(prefix));
Database.SaveResult attempt = Database.insert(plan, false);
String value = 'no saved plan';
if (attempt.isSuccess()) {
    WorkPlan saved = [SELECT WorkOrderId FROM WorkPlan WHERE Id=:plan.Id];
    value = saved.WorkOrderId == null ? 'null' : (saved.WorkOrderId == original.Id ? 'original' : 'other');
}
r = 'second=' + (seed.isSuccess() ? 'saved' : String.valueOf(seed.getErrors()[0].getStatusCode()))
    + '|plan=' + (attempt.isSuccess() ? 'saved' : String.valueOf(attempt.getErrors()[0].getStatusCode()))
    + '|WorkOrderId=' + value;
