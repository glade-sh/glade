public class Fz144 {
  public static void m() {
    List<AggregateResult> l = [SELECT toLabel(P__c) z, COUNT(Id) FROM MuPar__c GROUP BY P__c];
  }
}
