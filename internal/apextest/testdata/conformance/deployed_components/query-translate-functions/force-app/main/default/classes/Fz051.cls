public class Fz051 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(Pc__c) = 'x'];
  }
}
