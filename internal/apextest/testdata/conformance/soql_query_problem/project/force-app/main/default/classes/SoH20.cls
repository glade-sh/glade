public class SoH20 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT count(Id), Phone FROM Account GROUP BY Nope__c];
  }
}
