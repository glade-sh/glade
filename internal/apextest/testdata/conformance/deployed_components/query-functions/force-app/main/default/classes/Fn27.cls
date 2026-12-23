public class Fn27 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE toLabel(No__c) = 'x'];
  }
}
