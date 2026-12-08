@IsTest
private class DepthThree {
    // G-57-58-01/04/05: parent-to-child depth on the Apex route.
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel FROM Assets) FROM Contacts) FROM Account];
        System.assert(false, 'DEPTH3_OBS|levels=3 rows=' + rows.size());
    }
}