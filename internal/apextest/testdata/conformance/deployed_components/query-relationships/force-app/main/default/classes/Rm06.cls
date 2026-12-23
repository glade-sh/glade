public class Rm06 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Zorks__r) FROM Account WHERE Nope__c = null];
  }
}
