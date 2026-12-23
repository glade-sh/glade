public class Nt03 {
  public void m(Ngc q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
