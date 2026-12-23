public class Fz012 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c ORDER BY toLabel(Dt__c)];
  }
}
