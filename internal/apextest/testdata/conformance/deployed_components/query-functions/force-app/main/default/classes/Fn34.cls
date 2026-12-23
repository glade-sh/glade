public class Fn34 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE Id = null AND (DISTANCE(No__c, GEOLOCATION(1, 2), 'mi') < 20 OR Name = 'x')];
  }
}
