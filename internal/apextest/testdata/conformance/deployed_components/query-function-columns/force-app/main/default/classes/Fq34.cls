public class Fq34 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Mrs__r WHERE CALENDAR_YEAR(No__c) = 2020) FROM Account];
  }
}
