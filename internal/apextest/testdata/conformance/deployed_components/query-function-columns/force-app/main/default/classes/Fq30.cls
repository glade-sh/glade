public class Fq30 {
  public static void m() {
    List<AggregateResult> l = [SELECT COUNT(Id) FROM MrPar__c GROUP BY HOUR_IN_DAY(convertTimezone(No__c))];
  }
}
