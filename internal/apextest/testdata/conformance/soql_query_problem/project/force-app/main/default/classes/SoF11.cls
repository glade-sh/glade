public class SoF11 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Industry IN ('a') AND Nope__c = 'c'];
  }
}
