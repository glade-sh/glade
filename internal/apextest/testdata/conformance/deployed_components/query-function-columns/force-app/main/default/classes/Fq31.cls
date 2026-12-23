public class Fq31 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE DISTANCE(D__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
