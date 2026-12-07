@IsTest private class OracleSweepTest {
    @IsTest static void probe() {
  List<Account> rows = [SELECT Id,(SELECT Id,(SELECT Id,(SELECT Id,(SELECT Id FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account];
        System.assertEquals(0, rows.size());
        System.debug('ORACLE|DEPTH_OK levels=5');
    }
}
