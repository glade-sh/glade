public class Fz143 {
  public static void m() {
    List<AggregateResult> l = [SELECT COUNT(Id) FROM MuPar__c GROUP BY toLabel(P__c)];
  }
}
