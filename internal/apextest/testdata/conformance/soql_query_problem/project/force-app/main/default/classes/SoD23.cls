public class SoD23 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name != null AND Nope__c = 'c'];
  }
}
