public class Fn15 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE CALENDAR_YEAR(D__c) = 2020];
  }
}
