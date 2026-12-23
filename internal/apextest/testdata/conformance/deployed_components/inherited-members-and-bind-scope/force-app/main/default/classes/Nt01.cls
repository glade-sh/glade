public class Nt01 {
  public void m(Ngc q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Name IN :q];
  }
}
