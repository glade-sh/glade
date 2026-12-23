public class Fz076 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(Mp__c) = 'x'];
  }
}
