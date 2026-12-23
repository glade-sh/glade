public class SoF38 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WITH USER_MODE ORDER BY Nope__c];
  }
}
