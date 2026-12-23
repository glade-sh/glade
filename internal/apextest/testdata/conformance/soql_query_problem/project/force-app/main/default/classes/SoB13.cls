public class SoB13 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Description, count(Id) FROM Account GROUP BY Description, Nope__c];
  }
}
