public class Fz040 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(N__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
