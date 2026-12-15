String prefix = WorkOrder.SObjectType.getDescribe().getKeyPrefix() + '00000000000Z';
Id parent = Id.valueOf(prefix);
List<WorkPlan> plans = new List<WorkPlan>{
    new WorkPlan(Name='Missing parent only', ParentRecordId=parent),
    new WorkPlan(Name='Missing parent and order', ParentRecordId=parent, WorkOrderId=parent)
};
List<String> outcomes = new List<String>();
for (Database.SaveResult result : Database.insert(plans, false)) {
    if (result.isSuccess()) {
        outcomes.add('saved');
    } else {
        Database.Error failure = result.getErrors()[0];
        String message = failure.getMessage().replace(String.valueOf(parent), '<full>').replace(prefix, '<short>');
        outcomes.add(failure.getStatusCode() + ':' + message + ':' + String.join(failure.getFields(), ','));
    }
}
r = String.join(outcomes, '|');
