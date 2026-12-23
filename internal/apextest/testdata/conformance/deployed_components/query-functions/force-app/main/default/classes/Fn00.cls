public class Fn00 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE DISTANCE(Loc__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
