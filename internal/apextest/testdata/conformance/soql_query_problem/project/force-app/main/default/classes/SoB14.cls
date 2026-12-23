public class SoB14 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id FROM Account WHERE Description = 'a' AND Nope__c = 'b'];
  }
}
