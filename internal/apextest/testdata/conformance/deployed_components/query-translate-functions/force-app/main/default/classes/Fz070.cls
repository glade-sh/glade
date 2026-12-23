public class Fz070 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(P__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
