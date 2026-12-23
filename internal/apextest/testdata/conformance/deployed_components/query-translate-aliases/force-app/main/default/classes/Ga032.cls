public class Ga032 {
  public static void m() {
    List<SObject> l = [SELECT Id, toLabel(T__c), toLabel(D__c) z FROM MuPar__c];
  }
}
