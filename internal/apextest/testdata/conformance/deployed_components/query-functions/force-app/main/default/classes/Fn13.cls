public class Fn13 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c ORDER BY DISTANCE(Nor__r.No__c, GEOLOCATION(1, 2), 'mi')];
  }
}
