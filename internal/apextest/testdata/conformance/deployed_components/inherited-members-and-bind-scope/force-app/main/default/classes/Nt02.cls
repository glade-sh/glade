public class Nt02 {
  public void m(Ngb q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Name IN :q];
  }
}
