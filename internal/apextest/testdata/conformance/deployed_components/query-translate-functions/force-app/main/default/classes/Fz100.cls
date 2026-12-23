public class Fz100 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(An__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
