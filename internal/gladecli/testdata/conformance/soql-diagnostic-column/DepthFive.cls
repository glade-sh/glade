@IsTest
private class DepthFive {
    // G-57-58-01/04/05: parent-to-child depth on the Apex route.
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description,(SELECT LineItemNumber FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account];
        System.assert(false, 'DEPTH5_OBS|levels=5 rows=' + rows.size());
    }
}