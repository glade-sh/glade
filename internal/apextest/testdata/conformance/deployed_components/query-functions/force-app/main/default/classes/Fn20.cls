public class Fn20 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE toLabel(D__c) = 'x'];
  }
}
