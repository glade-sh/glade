public class Fn24 {
  public static void m() {
    List<AggregateResult> l = [SELECT COUNT(Id) FROM MqPar__c GROUP BY CALENDAR_YEAR(No__c)];
  }
}
