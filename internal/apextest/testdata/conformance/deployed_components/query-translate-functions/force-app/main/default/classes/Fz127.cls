public class Fz127 {
  public static void m() {
    List<MuPar__c> l = [SELECT Id FROM MuPar__c ORDER BY toLabel(Loc__Longitude__s)];
  }
}
