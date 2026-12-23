public class Fz141 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(T__c) = 'x' ORDER BY toLabel(T__c)];
  }
}
