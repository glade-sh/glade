public class Fz152 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE toLabel(T__c) = 'x' AND DISTANCE(T__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
