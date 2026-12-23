public class Fz134 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE DISTANCE(MuPar__c.T__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
