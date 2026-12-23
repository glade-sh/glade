public class Fq03 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(P__c) = 'x'];
  }
}
