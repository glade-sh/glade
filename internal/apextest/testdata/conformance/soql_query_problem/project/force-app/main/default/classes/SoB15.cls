public class SoB15 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id FROM Account ORDER BY Description, Nope__c];
  }
}
