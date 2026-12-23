public class SoF59 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Nope__c, Site FROM Account WHERE Id = NULL FOR UPDATE];
  }
}
