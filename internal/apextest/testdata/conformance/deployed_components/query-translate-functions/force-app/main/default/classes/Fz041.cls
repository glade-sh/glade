public class Fz041 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(N__c) = 'x'];
  }
}
