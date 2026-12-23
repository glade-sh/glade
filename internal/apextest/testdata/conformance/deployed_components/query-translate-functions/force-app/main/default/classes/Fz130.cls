public class Fz130 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c ORDER BY DISTANCE(T__c, GEOLOCATION(1, 2), 'mi')];
  }
}
