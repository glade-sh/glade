public class SoF17 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE IsDeleted = TRUE AND Nope__c = 'c'];
  }
}
