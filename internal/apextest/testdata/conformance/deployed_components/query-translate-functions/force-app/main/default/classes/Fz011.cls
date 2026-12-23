public class Fz011 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(Dt__c) = 'x'];
  }
}
