public class Fz120 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(CreatedDate, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
