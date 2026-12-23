public class Fz146 {
  public static void m() {
    List<Account> l = [SELECT Id FROM Account WHERE Id IN (SELECT Ac__c FROM MuPar__c WHERE toLabel(T__c) = 'x')];
  }
}
