public class Fq01 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(B__c) = 'x'];
  }
}
