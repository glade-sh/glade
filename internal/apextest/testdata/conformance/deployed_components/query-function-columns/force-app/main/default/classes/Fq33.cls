public class Fq33 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE DISTANCE(Loc__Latitude__s, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
