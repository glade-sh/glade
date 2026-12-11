String prefix = WorkOrder.SObjectType.getDescribe().getKeyPrefix() + '00000000000Z';
Id parent = Id.valueOf(prefix);
String full = String.valueOf(parent);
String first = prefix + (full.endsWith('AAA') ? 'AAC' : 'AAA');
String second = prefix + (full.endsWith('AAB') ? 'AAD' : 'AAB');
List<Database.SaveResult> seeds = Database.insert(new List<WorkOrder>{
    new WorkOrder(Id=first, Subject='Ambiguous first'),
    new WorkOrder(Id=second, Subject='Ambiguous second')
}, false);
Integer stored = [SELECT count() FROM WorkOrder WHERE Subject IN ('Ambiguous first','Ambiguous second')];
WorkPlan plan = new WorkPlan(Name='Ambiguous parent', ParentRecordId=parent);
Database.SaveResult attempt = Database.insert(plan, false);
String value = 'no saved plan';
if (attempt.isSuccess()) {
    WorkPlan saved = [SELECT WorkOrderId FROM WorkPlan WHERE Id=:plan.Id];
    String lookup = String.valueOf(saved.WorkOrderId);
    value = saved.WorkOrderId == null ? 'null' : (lookup.equals(first) ? 'first' : (lookup.equals(second) ? 'second' : (lookup.equals(full) ? 'canonical' : 'other')));
}
r = 'first=' + (seeds[0].isSuccess() ? 'saved' : String.valueOf(seeds[0].getErrors()[0].getStatusCode()))
    + '|second=' + (seeds[1].isSuccess() ? 'saved' : String.valueOf(seeds[1].getErrors()[0].getStatusCode()))
    + '|stored=' + stored + '|plan=' + (attempt.isSuccess() ? 'saved' : String.valueOf(attempt.getErrors()[0].getStatusCode()))
    + '|WorkOrderId=' + value;
