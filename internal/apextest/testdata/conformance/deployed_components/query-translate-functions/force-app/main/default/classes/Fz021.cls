public class Fz021 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(T__c) = 'x'];
  }
}
