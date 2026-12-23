public class Fz136 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c ORDER BY convertCurrency(Cu__c)];
  }
}
