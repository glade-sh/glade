public class SoB11 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id, Nope__c, (SELECT Id FROM Zorks__r) FROM Account];
  }
}
