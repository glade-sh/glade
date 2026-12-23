public class Fn07 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c ORDER BY DISTANCE(Acc__r.Loc__c, GEOLOCATION(1, 2), 'mi')];
  }
}
