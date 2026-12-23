public class Ak08 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT No__c FROM ActivityHistories) FROM Account];
  }
}
