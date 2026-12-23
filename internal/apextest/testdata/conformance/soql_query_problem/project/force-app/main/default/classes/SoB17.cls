public class SoB17 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 5 AND Nope__c = 'b'];
  }
}
