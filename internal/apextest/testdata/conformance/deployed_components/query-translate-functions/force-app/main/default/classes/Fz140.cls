public class Fz140 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c ORDER BY No__c, toLabel(T__c)];
  }
}
