public class Fz121 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(CreatedDate) = 'x'];
  }
}
