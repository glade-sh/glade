public class SoD19 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Owner.Nope__c = 'a' AND Name = 'b'];
  }
}
