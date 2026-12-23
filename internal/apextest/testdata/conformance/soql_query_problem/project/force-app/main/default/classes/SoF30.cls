public class SoF30 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account ORDER BY Name DESC NULLS FIRST, Nope__c];
  }
}
