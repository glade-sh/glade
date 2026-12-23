public class Fz003 {
  public static void m() {
    List<MuPar__c> l = [SELECT toLabel(Loc__c) z FROM MuPar__c];
  }
}
