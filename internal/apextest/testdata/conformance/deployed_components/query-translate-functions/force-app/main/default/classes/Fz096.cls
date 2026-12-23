public class Fz096 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(Fd__c) = 'x'];
  }
}
