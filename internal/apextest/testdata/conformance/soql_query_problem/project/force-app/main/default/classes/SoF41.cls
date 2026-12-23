public class SoF41 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, (SELECT Id FROM Contacts LIMIT 5), Nope__c FROM Account];
  }
}
