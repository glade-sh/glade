WorkOrder parent = new WorkOrder(Subject='Exact key parent');
insert parent;
String full = String.valueOf(parent.Id);
String alt = full.left(15) + 'B' + full.right(2);
try {
    List<WorkPlan> candidates = new List<WorkPlan>{
        new WorkPlan(Name='Alternate order', ParentRecordId=parent.Id, WorkOrderId=alt),
        new WorkPlan(Name='Alternate parent', ParentRecordId=alt)
    };
    List<String> outcomes = new List<String>();
    for (Database.SaveResult plan : Database.insert(candidates, false)) {
        if (plan.isSuccess()) {
            Id planId = plan.getId();
            WorkPlan saved = [SELECT WorkOrderId FROM WorkPlan WHERE Id=:planId];
            outcomes.add(saved.WorkOrderId == null ? 'null' :
                (String.valueOf(saved.WorkOrderId).equals(full) ? 'assigned-parent' :
                (String.valueOf(saved.WorkOrderId).equals(alt) ? 'alternate' : 'other')));
        } else {
            outcomes.add('unsaved/' + plan.getErrors()[0].getStatusCode());
        }
    }
    r = 'alternateOrder=' + outcomes[0] + '|alternateParent=' + outcomes[1];
} catch (Exception e) {
    r = 'exception=' + e.getTypeName() + '/' + e.getMessage().replace(alt, '[alternate]');
}
