public class SoF39 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' WITH USER_MODE ORDER BY Nope__c];
  }
}
