try {
  List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description,(SELECT LineItemNumber FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account];
  observed = 'DEPTH_OK levels=5';
} catch (System.QueryException e) {
  observed = 'EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage());
}
