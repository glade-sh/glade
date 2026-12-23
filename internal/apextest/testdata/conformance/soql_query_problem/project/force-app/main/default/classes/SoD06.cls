public class SoD06 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' AND Name = 'b' AND Nope__c = 'c'];
  }
}
