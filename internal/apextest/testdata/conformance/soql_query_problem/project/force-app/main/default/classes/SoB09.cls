public class SoB09 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id FROM Account WHERE Zork__r.Name = 'a' ORDER BY Nope__c];
  }
}
