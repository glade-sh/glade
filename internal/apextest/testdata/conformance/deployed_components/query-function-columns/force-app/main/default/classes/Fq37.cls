public class Fq37 {
  public static void m() {
    List<MrPar__c> l = [SELECT Id FROM MrPar__c WHERE  distance ( No__c , geolocation(1, 2), 'mi' ) < 20];
  }
}
