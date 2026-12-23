public class Fn21 {
  public static void m() {
    List<AggregateResult> l = [SELECT COUNT(Id) FROM MqPar__c GROUP BY Name HAVING MAX(D__c) = null];
  }
}
