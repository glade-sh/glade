public class SoH25 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Name FROM Account GROUP BY Name HAVING count(Nope__c) > 1];
  }
}
