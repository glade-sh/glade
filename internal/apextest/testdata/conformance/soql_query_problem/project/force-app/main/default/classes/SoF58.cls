public class SoF58 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' GROUP BY Id ORDER BY Nope__c];
  }
}
