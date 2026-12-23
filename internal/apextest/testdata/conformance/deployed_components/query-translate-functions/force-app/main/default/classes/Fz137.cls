public class Fz137 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c WHERE FORMAT(N__c) = 'x'];
  }
}
