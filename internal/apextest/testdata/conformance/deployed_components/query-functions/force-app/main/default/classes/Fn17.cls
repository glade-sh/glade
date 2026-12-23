public class Fn17 {
  public static void m() {
    List<AggregateResult> l = [SELECT COUNT(Id) FROM MqPar__c GROUP BY CALENDAR_YEAR(D__c)];
  }
}
