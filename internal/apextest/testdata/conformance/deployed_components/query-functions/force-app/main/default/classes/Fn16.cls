public class Fn16 {
  public static void m() {
    List<AggregateResult> l = [SELECT CALENDAR_YEAR(D__c) y FROM MqPar__c GROUP BY CALENDAR_YEAR(D__c)];
  }
}
