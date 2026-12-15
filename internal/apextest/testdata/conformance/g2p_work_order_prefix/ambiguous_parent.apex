String prefix = WorkOrder.SObjectType.getDescribe().getKeyPrefix() + '00000000000A';
List<WorkOrder> orders = new List<WorkOrder>{
    new WorkOrder(Id=prefix + 'AAA', Subject='Prefix candidate A'),
    new WorkOrder(Id=prefix + 'BBB', Subject='Prefix candidate B')
};
List<String> results = new List<String>();
for (Database.SaveResult seed : Database.insert(orders, false)) {
    results.add(seed.isSuccess() ? 'saved' : String.valueOf(seed.getErrors()[0].getStatusCode()));
}
List<WorkOrder> stored = [SELECT Id FROM WorkOrder WHERE Subject IN ('Prefix candidate A', 'Prefix candidate B')];
Boolean collision = stored.size() == 2 &&
    String.valueOf(stored[0].Id).left(15).equals(prefix) &&
    String.valueOf(stored[1].Id).left(15).equals(prefix);
Database.SaveResult plan = Database.insert(new WorkPlan(Name='Prefix lookup', ParentRecordId=Id.valueOf(prefix)), false);
String outcome;
if (plan.isSuccess()) {
    Id planId = plan.getId();
    WorkPlan saved = [SELECT WorkOrderId FROM WorkPlan WHERE Id=:planId];
    outcome = saved.WorkOrderId == null ? 'null' :
        (saved.WorkOrderId == orders[0].Id ? 'first' : (saved.WorkOrderId == orders[1].Id ? 'second' : 'other'));
} else {
    outcome = 'unsaved/' + plan.getErrors()[0].getStatusCode();
}
r = 'seed=' + String.join(results, ',') + '|stored=' + stored.size() + '|collision=' + collision + '|WorkOrderId=' + outcome;
