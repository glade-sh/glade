public class SoD36 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id, (SELECT Id FROM Contacts WHERE Name = 'a' AND Name = 'b'), Nope__c FROM Account];
  }
}
