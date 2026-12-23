public class SoF15 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE AnnualRevenue = 5.50 AND Nope__c = 'c'];
  }
}
