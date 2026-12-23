public class Fn05 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id, DISTANCE(No__c, GEOLOCATION(1, 2), 'mi') d FROM MqPar__c];
  }
}
