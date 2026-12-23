public class Fz006 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(D__c) = 'x'];
  }
}
