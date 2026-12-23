public class Nt00 {
  public void m(Ngb q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
