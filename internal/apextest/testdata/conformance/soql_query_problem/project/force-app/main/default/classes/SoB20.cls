public class SoB20 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = :i ORDER BY Nope__c];
  }
}
