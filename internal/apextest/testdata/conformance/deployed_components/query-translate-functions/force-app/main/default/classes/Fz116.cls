public class Fz116 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(OwnerId) = 'x'];
  }
}
