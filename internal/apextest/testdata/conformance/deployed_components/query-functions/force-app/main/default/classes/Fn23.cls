public class Fn23 {
  public static void m() {
    List<AggregateResult> l = [SELECT CALENDAR_YEAR(No__c) y FROM MqPar__c GROUP BY CALENDAR_YEAR(No__c)];
  }
}
