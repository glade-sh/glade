public class Fn08 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id, DISTANCE(Acc__r.Loc__c, GEOLOCATION(1, 2), 'mi') d FROM MqPar__c];
  }
}
