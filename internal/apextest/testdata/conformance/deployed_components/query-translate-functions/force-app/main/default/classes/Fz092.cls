public class Fz092 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c ORDER BY toLabel(Fn__c)];
  }
}
