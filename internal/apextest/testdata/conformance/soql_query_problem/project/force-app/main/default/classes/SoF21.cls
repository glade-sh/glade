public class SoF21 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Name NOT IN ('a') AND Nope__c = 'c'];
  }
}
