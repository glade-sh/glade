public class SoH31 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Name, toLabel(Nope__c) FROM Account GROUP BY Name];
  }
}
