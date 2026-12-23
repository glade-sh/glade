public class Rm05 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Zorks__r), Nope__c FROM Account];
  }
}
