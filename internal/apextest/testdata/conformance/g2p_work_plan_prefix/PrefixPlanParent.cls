public class PrefixPlanParent {
    private static String observe(String parent, Id expected) {
        WorkPlan plan = new WorkPlan(Name='Prefix plan', ParentRecordId=parent);
        Database.SaveResult result = Database.insert(plan, false);
        if (!result.isSuccess()) {
            Database.Error error = result.getErrors()[0];
            String detail = error.getMessage();
            if (parent.length() == 18) {
                detail = detail.replace(parent, '<supplied>');
            }
            detail = detail.replace(parent.left(15), '<stem>');
            return PrefixOrderPair.status(result) + '|fields=' + String.join(error.getFields(), ',') +
                '|message=' + detail + '|savedId=' + (result.getId() != null);
        }
        Id planId = result.getId();
        WorkPlan stored = [SELECT WorkOrderId FROM WorkPlan WHERE Id=:planId];
        if (stored.WorkOrderId == null) {
            return 'saved|WorkOrderId=null';
        }
        return 'saved|WorkOrderId=' + (stored.WorkOrderId == expected ? 'expected' : 'other');
    }

    public static String seeded() {
        String seeds = PrefixOrderPair.seed();
        String shortKey = PrefixOrderPair.stem();
        return seeds + '|plan=' + observe(shortKey, Id.valueOf(shortKey));
    }

    public static String live() {
        WorkOrder orderRow = new WorkOrder(Subject='Live prefix control');
        insert orderRow;
        String full = String.valueOf(orderRow.Id);
        String shortKey = full.left(15);
        String alternate = shortKey + (full.endsWith('AAA') ? 'BBB' : 'AAA');
        return 'short=' + observe(shortKey, orderRow.Id) + '|alternate=' + observe(alternate, orderRow.Id);
    }
}
