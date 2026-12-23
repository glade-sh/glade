public class SoF42 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, (SELECT Id FROM Contacts LIMIT :i), Nope__c FROM Account];
  }
}
