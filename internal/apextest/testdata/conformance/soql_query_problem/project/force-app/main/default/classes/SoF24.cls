public class SoF24 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Account.Name = 'x' AND Nope__c = 'c'];
  }
}
