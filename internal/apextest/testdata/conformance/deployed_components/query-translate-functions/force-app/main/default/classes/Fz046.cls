public class Fz046 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(Cu__c) = 'x'];
  }
}
