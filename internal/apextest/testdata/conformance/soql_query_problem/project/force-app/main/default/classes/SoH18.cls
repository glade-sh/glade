public class SoH18 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Phone, count(Nope__c) FROM Account GROUP BY Name];
  }
}
