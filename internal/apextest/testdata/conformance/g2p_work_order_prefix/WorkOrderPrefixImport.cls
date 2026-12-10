@IsTest
private class WorkOrderPrefixImport {
    private static String failure(Exception e) {
        if (e instanceof DmlException) {
            DmlException d = (DmlException)e;
            if (d.getNumDml() > 0) {
                return d.getTypeName() + '/' + d.getDmlStatusCode(0);
            }
        }
        return e.getTypeName() + '/' + e.getMessage().replaceAll('\\b[0-9][A-Za-z0-9]{14}([A-Za-z0-9]{3})?\\b', '[Id]');
    }

    private static String loadPlan(String resource, List<WorkOrder> orders) {
        try {
            List<WorkPlan> plans = Test.loadData(WorkPlan.SObjectType, resource);
            Id planId = plans[0].Id;
            WorkPlan saved = [SELECT WorkOrderId FROM WorkPlan WHERE Id=:planId];
            if (saved.WorkOrderId == null) {
                return 'null';
            }
            for (WorkOrder candidate : orders) {
                if (candidate.Id == saved.WorkOrderId) {
                    return candidate.Subject;
                }
            }
            return 'other';
        } catch (Exception e) {
            return 'error/' + failure(e);
        }
    }

    @IsTest static void observe() {
        String parents;
        List<WorkOrder> orders = new List<WorkOrder>();
        try {
            orders = Test.loadData(WorkOrder.SObjectType, 'PrefixOrders');
            parents = 'count=' + orders.size();
            if (orders.size() == 2) {
                parents += ',samePrefix=' + String.valueOf(orders[0].Id).left(15).equals(String.valueOf(orders[1].Id).left(15));
            }
        } catch (Exception e) {
            parents = 'error/' + failure(e);
        }
        List<WorkOrder> stored = [SELECT Id FROM WorkOrder WHERE Subject IN ('First order', 'Second order')];
        parents += ',stored=' + stored.size();
        if (stored.size() == 2) {
            parents += ',storedSamePrefix=' + String.valueOf(stored[0].Id).left(15).equals(String.valueOf(stored[1].Id).left(15));
        }
        String exact = loadPlan('PrefixExactPlan', orders);
        String shortRef = loadPlan('PrefixShortPlan', orders);
        System.assert(false, 'OBS|parents=' + parents + '|exact.WorkOrderId=' + exact + '|short.WorkOrderId=' + shortRef);
    }
}
