public class Fn30 {
  public static void m() {
    List<MqPar__c> l = [SELECT Id FROM MqPar__c WHERE Nix__c = 1 AND DISTANCE(No__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
