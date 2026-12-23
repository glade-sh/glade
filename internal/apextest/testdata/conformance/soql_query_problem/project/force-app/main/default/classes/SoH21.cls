public class SoH21 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Phone, count(Id) FROM Account GROUP BY Name HAVING count(Nope__c) > 1];
  }
}
