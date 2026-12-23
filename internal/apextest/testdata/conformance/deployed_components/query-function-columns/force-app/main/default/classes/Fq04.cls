public class Fq04 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(Fm__c) = 'x'];
  }
}
