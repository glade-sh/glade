public class Fn03 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE DISTANCE(No__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
