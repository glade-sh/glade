public class Fn28 {
  public static void m() {
    List<AggregateResult> l = [SELECT COUNT(Id) FROM MqPar__c GROUP BY Name HAVING MAX(No__c) = null];
  }
}
