public class Fz000 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(Loc__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
