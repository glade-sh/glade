public class Ga036 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(T__c) z FROM MuPar__c GROUP BY T__c];
  }
}
