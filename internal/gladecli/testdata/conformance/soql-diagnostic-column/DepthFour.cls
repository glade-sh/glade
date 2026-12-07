@IsTest
private class DepthFour {
    // G-57-58-01/04/05: parent-to-child depth on the Apex route.
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account];
        System.assert(false, 'DEPTH4_OBS|levels=4 rows=' + rows.size());
    }
}