public class Fn22 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE CALENDAR_YEAR(No__c) = 2020];
  }
}
