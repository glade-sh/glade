public class Fz138 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE convertCurrency(Cu__c) = 1];
  }
}
