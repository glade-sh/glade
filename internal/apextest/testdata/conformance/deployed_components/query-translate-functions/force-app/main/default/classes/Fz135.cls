public class Fz135 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c ORDER BY FORMAT(N__c)];
  }
}
