public class SoD10 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' AND ((Name = 'b' OR Nope__c = 'c'))];
  }
}
