@IsTest
private class WorkOrderPrefixMissing {
    @IsTest static void observe() {
        String outcome;
        try {
            List<WorkPlan> plans = Test.loadData(WorkPlan.SObjectType, 'PrefixNoParent');
            outcome = 'returned=' + plans.size();
        } catch (Exception e) {
            outcome = e.getTypeName() + '/' + e.getMessage();
        }
        System.assert(false, 'OBS|' + outcome);
    }
}
