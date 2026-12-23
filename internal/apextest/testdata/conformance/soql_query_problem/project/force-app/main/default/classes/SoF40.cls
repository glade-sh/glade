public class SoF40 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, (SELECT Id FROM Contacts ORDER BY Name), Nope__c FROM Account];
  }
}
