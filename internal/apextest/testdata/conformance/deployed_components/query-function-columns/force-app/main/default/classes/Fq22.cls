public class Fq22 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c ORDER BY toLabel(No__c)];
  }
}
