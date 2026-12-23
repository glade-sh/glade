public class SoD34 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id, (SELECT Id FROM Contacts WHERE Name = 'a' AND Nope__c = 'b') FROM Account];
  }
}
