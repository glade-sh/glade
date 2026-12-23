public class Ak14 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM OpenActivities WHERE Act__c = 'x') FROM Account];
  }
}
