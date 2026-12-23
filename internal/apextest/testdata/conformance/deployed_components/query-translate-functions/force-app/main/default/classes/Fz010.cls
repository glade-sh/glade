public class Fz010 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(Dt__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
