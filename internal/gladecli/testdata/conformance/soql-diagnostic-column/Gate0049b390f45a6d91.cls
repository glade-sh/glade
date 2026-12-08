@IsTest private class Gate0049b390f45a6d91 { public class SwpSched implements Schedulable { public void execute(SchedulableContext c) {} } @IsTest static void probe() { String observed = 'UNSET'; try {
try {
  List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description,(SELECT LineItemNumber FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account];
  observed = 'DEPTH_OK levels=5';
} catch (System.QueryException e) {
  observed = 'EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage());
}

} catch (Exception e) { observed = 'EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage()); } System.assert(false, 'ORACLE|' + observed); } }
