public class Fn02 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id, DISTANCE(Loc__c, GEOLOCATION(1, 2), 'mi') d FROM MqPar__c];
  }
}
