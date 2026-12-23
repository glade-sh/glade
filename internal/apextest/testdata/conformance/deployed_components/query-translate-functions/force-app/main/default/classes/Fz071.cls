public class Fz071 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(P__c) = 'x'];
  }
}
