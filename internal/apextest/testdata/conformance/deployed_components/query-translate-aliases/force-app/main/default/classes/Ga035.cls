public class Ga035 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(T__c) FROM MuPar__c GROUP BY T__c];
  }
}
