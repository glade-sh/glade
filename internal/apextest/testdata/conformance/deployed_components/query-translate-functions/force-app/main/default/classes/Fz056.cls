public class Fz056 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(Em__c) = 'x'];
  }
}
