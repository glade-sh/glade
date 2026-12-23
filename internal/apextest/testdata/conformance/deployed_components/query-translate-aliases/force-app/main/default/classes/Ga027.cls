public class Ga027 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(IsDeleted) FROM MuPar__c];
  }
}
