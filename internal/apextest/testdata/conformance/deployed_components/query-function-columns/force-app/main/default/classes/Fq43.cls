public class Fq43 {
  public static void m() {
    List<AggregateResult> l = [SELECT COUNT(Id) FROM MrPar__c GROUP BY Name HAVING CALENDAR_YEAR(No__c) = 2020];
  }
}
