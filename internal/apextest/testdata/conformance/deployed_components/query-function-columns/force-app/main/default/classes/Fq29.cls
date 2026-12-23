public class Fq29 {
  public static void m() {
    List<AggregateResult> l = [SELECT HOUR_IN_DAY(convertTimezone(No__c)) h, COUNT(Id) FROM MrPar__c GROUP BY HOUR_IN_DAY(convertTimezone(No__c))];
  }
}
