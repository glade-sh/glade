public class Ak07 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT No__c FROM OpenActivities) FROM Account];
  }
}
