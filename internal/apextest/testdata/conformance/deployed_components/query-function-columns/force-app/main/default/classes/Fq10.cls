public class Fq10 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(CreatedDate) = 'x'];
  }
}
