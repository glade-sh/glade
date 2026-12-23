public class Fz036 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(B__c) = 'x'];
  }
}
