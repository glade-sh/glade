public class SoH08 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, (SELECT Nope__c FROM Contacts) FROM Account WHERE Zork__r.Name = 'a'];
  }
}
