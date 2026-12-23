public class SoF29 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account ORDER BY Name NULLS LAST, Nope__c];
  }
}
