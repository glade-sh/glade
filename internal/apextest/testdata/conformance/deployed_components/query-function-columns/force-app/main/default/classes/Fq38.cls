public class Fq38 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE No__c = 1 ORDER BY CALENDAR_YEAR(Nix__c)];
  }
}
