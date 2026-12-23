public class Fq09 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(Id) = 'x'];
  }
}
