public class Fq00 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(T__c) = 'x'];
  }
}
