public class Rm04 {
  public static void m() {
    List<Account> l = [SELECT Id, Nope__c, (SELECT Id FROM Zorks__r) FROM Account];
  }
}
