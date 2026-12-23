public class Fq11 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(Acc__r.No__c) = 'x'];
  }
}
