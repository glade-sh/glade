public class Nt04 {
  public void m(Ngb q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Id = :q];
  }
}
