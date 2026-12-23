public class Nt09 {
  public void m(Iterable<Id> q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
