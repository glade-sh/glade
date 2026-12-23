public class Ak13 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Act__c FROM Tasks) FROM Account];
  }
}
