public class Fz142 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE No__c = 1 ORDER BY toLabel(T__c)];
  }
}
