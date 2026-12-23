public class Fz081 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(Ac__c) = 'x'];
  }
}
