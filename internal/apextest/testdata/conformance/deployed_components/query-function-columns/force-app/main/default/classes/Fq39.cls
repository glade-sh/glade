public class Fq39 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE CALENDAR_YEAR(MrPar__c.No__c) = 2020];
  }
}
