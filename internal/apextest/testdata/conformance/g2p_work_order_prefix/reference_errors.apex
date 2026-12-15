WorkOrder parent = new WorkOrder(Subject='Reference diagnostics');
insert parent;
String full = String.valueOf(parent.Id);
String alt = full.left(15) + 'B' + full.right(2);
String absent = full.left(3) + '00000000000A';
List<WorkPlan> plans = new List<WorkPlan>{
    new WorkPlan(Name='Malformed order', ParentRecordId=parent.Id, WorkOrderId=alt),
    new WorkPlan(Name='Malformed parent', ParentRecordId=alt),
    new WorkPlan(Name='Missing parent', ParentRecordId=Id.valueOf(absent))
};
List<String> outcomes = new List<String>();
for (Database.SaveResult plan : Database.insert(plans, false)) {
    if (plan.isSuccess()) {
        outcomes.add('saved');
    } else {
        for (Database.Error fault : plan.getErrors()) {
            String message = fault.getMessage().replace(alt, '[alternate]').replace(String.valueOf(Id.valueOf(absent)), '[absent18]').replace(absent, '[absent15]');
            outcomes.add(fault.getStatusCode() + '/' + String.join(fault.getFields(), ',') + '/' + message);
        }
    }
}
r = String.join(outcomes, '|');
