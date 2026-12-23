public class Fq24 {
  public static void m() {
    List<AggregateResult> l = [SELECT FORMAT(No__c) f, COUNT(Id) FROM MrPar__c GROUP BY Name];
  }
}
