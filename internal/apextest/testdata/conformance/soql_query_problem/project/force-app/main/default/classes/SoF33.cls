public class SoF33 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Name, count(Id) c, max(Nope__c) FROM Account GROUP BY Name];
  }
}
