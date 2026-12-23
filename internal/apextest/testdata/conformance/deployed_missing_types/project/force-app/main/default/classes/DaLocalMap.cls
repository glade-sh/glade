public class DaLocalMap {
  public static void run() {
    Map<Id, Zed__c> zs = new Map<Id, Zed__c>([SELECT Id FROM Zed__c]);
    String s = zs.get(null).Name;
    zs.values();
    for (Id k : zs.keySet()) { System.debug(k); }
  }
}
