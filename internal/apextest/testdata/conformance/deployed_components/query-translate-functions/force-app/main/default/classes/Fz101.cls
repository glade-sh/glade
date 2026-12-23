public class Fz101 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(An__c) = 'x'];
  }
}
