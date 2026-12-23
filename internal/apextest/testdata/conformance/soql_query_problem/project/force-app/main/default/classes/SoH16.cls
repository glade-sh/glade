public class SoH16 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Phone, Nope__c FROM Account GROUP BY Name];
  }
}
