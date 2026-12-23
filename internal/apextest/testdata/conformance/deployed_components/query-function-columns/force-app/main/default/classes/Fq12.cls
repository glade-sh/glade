public class Fq12 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(Loc__c) = 'x'];
  }
}
