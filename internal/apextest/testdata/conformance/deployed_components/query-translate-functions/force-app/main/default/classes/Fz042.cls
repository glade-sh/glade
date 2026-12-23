public class Fz042 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c ORDER BY toLabel(N__c)];
  }
}
