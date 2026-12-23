public class Fq25 {
  public static void m() {
    List<AggregateResult> l = [SELECT FORMAT(MAX(No__c)) f FROM MrPar__c];
  }
}
