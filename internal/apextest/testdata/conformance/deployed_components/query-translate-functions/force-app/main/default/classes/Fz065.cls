public class Fz065 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(Ur__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
