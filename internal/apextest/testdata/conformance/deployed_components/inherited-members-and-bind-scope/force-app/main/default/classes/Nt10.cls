public class Nt10 {
  public void m(Set<Id> q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
