public class Fz133 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(Ac__r.BillingAddress, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
