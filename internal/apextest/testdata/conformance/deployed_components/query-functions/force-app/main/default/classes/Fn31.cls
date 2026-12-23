public class Fn31 {
  public static void m() {
    List<MqPar__c> l = [SELECT Nix__c FROM MqPar__c WHERE DISTANCE(No__c, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
