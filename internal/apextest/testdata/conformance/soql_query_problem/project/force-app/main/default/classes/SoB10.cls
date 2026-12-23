public class SoB10 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id, (SELECT Id FROM Zorks__r), Nope__c FROM Account];
  }
}
