public class Fn12 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE DISTANCE(Nor__r.No__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
