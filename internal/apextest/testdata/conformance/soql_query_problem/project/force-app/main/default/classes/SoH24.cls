public class SoH24 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Phone, Nope__c, count(Id) FROM Account GROUP BY Name, Nope__c];
  }
}
