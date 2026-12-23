// Dynamic get of WorkCapacityUsage.ServiceTerritoryId on a new row in a saved test.
// HEAD: 'null' at 55-58. Merge base: 'System.SObjectException'.
// Passed means Salesforce agrees with HEAD.
@IsTest
private class CapacityGetIstest {
    @IsTest
    static void probe() {
        String got;
        try {
            SObject row = Schema.getGlobalDescribe().get('workcapacityusage').newSObject();
            got = String.valueOf(row.get('ServiceTerritoryId'));
        } catch (Exception e) {
            got = e.getTypeName();
        }
        System.assertEquals('null', got);
    }
}
