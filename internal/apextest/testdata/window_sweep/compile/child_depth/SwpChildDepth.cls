public class SwpChildDepth {
  public void run() {
    List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description,(SELECT LineItemNumber FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account];
    System.debug(rows.size());
  }
}
