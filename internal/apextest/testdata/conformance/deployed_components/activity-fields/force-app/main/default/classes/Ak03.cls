public class Ak03 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Act__c FROM ActivityHistories) FROM Account];
  }
}
