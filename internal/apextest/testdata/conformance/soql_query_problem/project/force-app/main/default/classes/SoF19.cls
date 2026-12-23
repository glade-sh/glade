public class SoF19 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE name = 'a' AND nope__c = 'c'];
  }
}
