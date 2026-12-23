public class Fz123 {
  public static void m() {
    List<MuPar__c> l = [SELECT toLabel(CreatedDate) z FROM MuPar__c];
  }
}
