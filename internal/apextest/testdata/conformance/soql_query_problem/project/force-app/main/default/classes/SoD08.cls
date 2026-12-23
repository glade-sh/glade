public class SoD08 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE (Name = 'a' AND Name = 'x') OR Nope__c = 'c'];
  }
}
