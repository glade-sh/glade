public class Fz016 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(Ti__c) = 'x'];
  }
}
