public class Ak02 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Act__c FROM OpenActivities) FROM Account];
  }
}
