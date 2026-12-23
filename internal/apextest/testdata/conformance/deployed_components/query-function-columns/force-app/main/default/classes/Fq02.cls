public class Fq02 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(N__c) = 'x'];
  }
}
