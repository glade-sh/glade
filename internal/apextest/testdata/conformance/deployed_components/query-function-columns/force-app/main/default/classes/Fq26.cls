public class Fq26 {
  public static void m() {
    List<MrPar__c> l = [SELECT FORMAT(convertCurrency(No__c)) f FROM MrPar__c];
  }
}
