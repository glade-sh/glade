public class Nt16 {
  public void m(Integer q) {
    List<SObject> o = [SELECT Id FROM Account WHERE NumberOfEmployees IN :q];
  }
}
