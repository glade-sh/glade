public class Fq36 {
  public static void m() {
    List<Account> l = [SELECT Id FROM Account WHERE Id IN (SELECT Acc__c FROM MrPar__c WHERE CALENDAR_YEAR(No__c) = 2020)];
  }
}
