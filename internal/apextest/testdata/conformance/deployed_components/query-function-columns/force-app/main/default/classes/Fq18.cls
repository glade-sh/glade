public class Fq18 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE No__c = 1 AND toLabel(T__c) = 'x'];
  }
}
