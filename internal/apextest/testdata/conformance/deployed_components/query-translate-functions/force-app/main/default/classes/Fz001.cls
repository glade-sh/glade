public class Fz001 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(Loc__c) = 'x'];
  }
}
