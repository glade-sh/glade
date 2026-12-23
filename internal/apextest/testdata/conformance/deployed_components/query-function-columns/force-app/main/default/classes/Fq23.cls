public class Fq23 {
  public static void m() {
    List<AggregateResult> l = [SELECT toLabel(No__c), COUNT(Id) FROM MrPar__c GROUP BY No__c];
  }
}
