public class SoF31 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account ORDER BY Name asc nulls last, Nope__c];
  }
}
