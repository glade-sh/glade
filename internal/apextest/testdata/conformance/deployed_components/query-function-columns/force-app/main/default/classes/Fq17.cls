public class Fq17 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE toLabel(T__c) = 'x' AND No__c = 1];
  }
}
