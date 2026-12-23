public class Fz151 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE NOT toLabel(T__c) = 'x'];
  }
}
