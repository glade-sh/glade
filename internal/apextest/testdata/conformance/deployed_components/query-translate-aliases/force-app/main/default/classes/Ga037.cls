public class Ga037 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(P__c), COUNT(Id) FROM MuPar__c GROUP BY P__c];
  }
}
