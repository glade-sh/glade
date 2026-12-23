public class Fz060 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(Ph__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
