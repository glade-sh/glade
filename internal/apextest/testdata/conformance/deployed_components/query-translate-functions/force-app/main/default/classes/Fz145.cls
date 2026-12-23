public class Fz145 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Mus__r WHERE toLabel(T__c) = 'x') FROM Account];
  }
}
