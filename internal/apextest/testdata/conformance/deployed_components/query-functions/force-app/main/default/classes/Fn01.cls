public class Fn01 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c ORDER BY DISTANCE(Loc__c, GEOLOCATION(1, 2), 'mi')];
  }
}
