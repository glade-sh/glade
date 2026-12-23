public class SoF52 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, TYPEOF What WHEN Account THEN Nope__c END FROM Event];
  }
}
