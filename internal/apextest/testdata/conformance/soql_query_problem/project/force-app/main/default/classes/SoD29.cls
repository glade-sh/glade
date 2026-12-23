public class SoD29 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' ORDER BY Nope__c];
  }
}
