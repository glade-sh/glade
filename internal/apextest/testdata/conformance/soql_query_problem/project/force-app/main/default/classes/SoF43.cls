public class SoF43 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id,(SELECT Id FROM Contacts), Nope__c FROM Account];
  }
}
