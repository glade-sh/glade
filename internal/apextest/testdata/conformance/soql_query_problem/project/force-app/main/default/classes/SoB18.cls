public class SoB18 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id FROM Account WHERE Nope__c = 'b' AND Name = 5];
  }
}
