public class Fz125 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(Loc__Longitude__s, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
