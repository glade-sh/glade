public class Ga038 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(T__c), COUNT(Id) FROM MuPar__c GROUP BY T__c];
  }
}
