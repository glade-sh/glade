public class SoD30 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' AND Name = 'b' ORDER BY Nope__c];
  }
}
