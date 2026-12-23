public class Fz131 {
  public static void m() {
    List<MuPar__c> l = [SELECT DISTANCE(T__c, GEOLOCATION(1, 2), 'mi') d FROM MuPar__c];
  }
}
