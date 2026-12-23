public class Fq07 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(Acc__r.Name) = 'x'];
  }
}
