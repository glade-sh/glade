public class SoE1 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id
      FROM Account
      WHERE Name = 'a' AND Nope__c = 'b'];
  }
}
