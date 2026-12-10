public class PrefixPlanImport {
    public static String imported() {
        List<WorkOrder> orders;
        try {
            orders = Test.loadData(WorkOrder.SObjectType, 'PrefixOrders');
        } catch (DmlException error) {
            return 'orders=' + error.getDmlStatusCode(0);
        } catch (Exception error) {
            String detail = error.getMessage().replace(PrefixOrderPair.stem() + 'AAA', '<east>');
            return 'orders=' + error.getTypeName() + '|' + detail;
        }
        Integer matches = 0;
        List<WorkOrder> stored = [SELECT Id FROM WorkOrder WHERE Subject IN ('Prefix pair east', 'Prefix pair west') ORDER BY Subject];
        for (WorkOrder row : stored) {
            if (String.valueOf(row.Id).left(15).equals(PrefixOrderPair.stem())) {
                matches++;
            }
        }
        String prefix = 'orders=' + orders.size() + '|stored=' + stored.size() + '|storedWithPrefix=' + matches;
        try {
            Test.loadData(WorkPlan.SObjectType, 'PrefixPlans');
            WorkPlan saved = [SELECT WorkOrderId FROM WorkPlan WHERE Name='Prefix plan'];
            String resolved = saved.WorkOrderId == null ? 'null' : 'other';
            if (stored.size() == 2 && saved.WorkOrderId != null) {
                if (saved.WorkOrderId == stored[0].Id) {
                    resolved = 'east';
                } else if (saved.WorkOrderId == stored[1].Id) {
                    resolved = 'west';
                }
            }
            return prefix + '|WorkOrderId=' + resolved;
        } catch (DmlException error) {
            return prefix + '|plan=' + error.getDmlStatusCode(0);
        } catch (Exception error) {
            return prefix + '|plan=' + error.getTypeName() + '|' + error.getMessage();
        }
    }
}
