public class Fn06 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE DISTANCE(Acc__r.Loc__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
