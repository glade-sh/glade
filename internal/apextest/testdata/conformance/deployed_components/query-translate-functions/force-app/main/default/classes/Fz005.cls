public class Fz005 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(D__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
