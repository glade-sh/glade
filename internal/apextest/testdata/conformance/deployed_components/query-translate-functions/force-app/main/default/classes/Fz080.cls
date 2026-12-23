public class Fz080 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(Ac__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
